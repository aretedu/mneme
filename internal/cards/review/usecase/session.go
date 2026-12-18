package usecase

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"time"
	"uuid"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/aretedu/mneme/internal/cards/review/domain"
	"github.com/aretedu/mneme/kit/telemetry"
)

const (
	previewItems = 3
	allSteps     = 1 << 20
)

type deckData struct {
	cards  []Card
	byID   map[uuid.UUID]Card
	states map[uuid.UUID]domain.State
}

func (d deckData) has(id uuid.UUID) bool {
	_, ok := d.byID[id]
	return ok
}

func (d deckData) seen(id uuid.UUID) bool {
	state, ok := d.states[id]
	return ok && !state.IsNew()
}

func (s *Service) load(ctx context.Context, userID, deckID uuid.UUID) (deckData, error) {
	exists, err := s.cards.DeckExists(ctx, userID, deckID)
	if err != nil {
		return deckData{}, fmt.Errorf("check deck %s: %w", deckID, err)
	}

	if !exists {
		return deckData{}, domain.ErrDeckNotFound
	}

	cards, err := s.cards.List(ctx, userID, &deckID)
	if err != nil {
		return deckData{}, fmt.Errorf("list cards: %w", err)
	}

	data := deckData{
		cards: cards, byID: make(map[uuid.UUID]Card, len(cards)), states: make(map[uuid.UUID]domain.State, len(cards)),
	}
	if len(cards) == 0 {
		return data, nil
	}

	ids := make([]uuid.UUID, 0, len(cards))
	for _, card := range cards {
		ids = append(ids, card.ID)
		data.byID[card.ID] = card
	}

	states, err := s.repo.ListByCards(ctx, userID, ids)
	if err != nil {
		return deckData{}, fmt.Errorf("list review states: %w", err)
	}

	for _, state := range states {
		data.states[state.CardID] = state
	}

	return data, nil
}

func deckSpan(ctx context.Context, name string, deckID uuid.UUID) (context.Context, trace.Span) {
	return tracer.Start(ctx, name, trace.WithAttributes(attribute.String("mneme.deck_id", deckID.String())))
}

func (s *Service) current(
	ctx context.Context, userID, deckID uuid.UUID, data deckData,
) (domain.Session, bool, error) {
	session, ok, err := s.repo.FindSession(ctx, userID, deckID)
	if err != nil || !ok {
		return domain.Session{}, false, err
	}

	kept, changed := session.Keep(data.has)
	if !changed {
		return session, true, nil
	}

	kept.UpdatedAt = s.now()
	if err := s.repo.SaveSession(ctx, kept); err != nil {
		return domain.Session{}, false, err
	}

	kept.Version++

	return kept, true, nil
}

func (s *Service) Session(
	ctx context.Context, userID, deckID uuid.UUID, loc *time.Location,
) (_ SessionView, err error) {
	ctx, span := deckSpan(ctx, "review.Session", deckID)
	defer func() { telemetry.End(span, err) }()

	data, err := s.load(ctx, userID, deckID)
	if err != nil {
		return SessionView{}, err
	}

	session, ok, err := s.current(ctx, userID, deckID, data)
	if err != nil {
		return SessionView{}, err
	}

	if ok && !session.Finished() {
		return s.view(session, data), nil
	}

	loc = locationOrUTC(loc)

	plan, err := s.plan(ctx, userID, data.cards, data.states, loc)
	if err != nil {
		return SessionView{}, err
	}

	ids := make([]uuid.UUID, 0, len(plan.due)+len(plan.fresh))
	for _, item := range slices.Concat(plan.due, plan.fresh) {
		ids = append(ids, item.Card.ID)
	}

	now := s.now()

	if len(ids) == 0 {
		if ok && !session.UpdatedAt.Before(domain.StartOfDay(now, loc)) {
			return s.view(session, data), nil
		}

		return s.view(domain.NewSession(userID, deckID, domain.SessionDue, nil, now), data), nil
	}

	return s.start(ctx, domain.NewSession(userID, deckID, domain.SessionDue, ids, now), data)
}

func (s *Service) StartRound(
	ctx context.Context, userID, deckID uuid.UUID, _ *time.Location,
) (_ SessionView, err error) {
	ctx, span := deckSpan(ctx, "review.StartRound", deckID)
	defer func() { telemetry.End(span, err) }()

	data, err := s.load(ctx, userID, deckID)
	if err != nil {
		return SessionView{}, err
	}

	return s.round(ctx, userID, deckID, data)
}

func (s *Service) round(ctx context.Context, userID, deckID uuid.UUID, data deckData) (SessionView, error) {
	var seen, fresh []Card

	for _, card := range data.cards {
		if data.seen(card.ID) {
			seen = append(seen, card)
		} else {
			fresh = append(fresh, card)
		}
	}

	slices.SortStableFunc(seen, func(a, b Card) int {
		x, y := data.states[a.ID], data.states[b.ID]
		if c := cmp.Compare(x.ReviewedAt.UnixMicro(), y.ReviewedAt.UnixMicro()); c != 0 {
			return c
		}

		return cmp.Compare(x.Reviews, y.Reviews)
	})

	ids := make([]uuid.UUID, 0, len(data.cards))
	for _, card := range slices.Concat(seen, fresh) {
		ids = append(ids, card.ID)
	}

	session := domain.NewSession(userID, deckID, domain.SessionRound, ids, s.now())
	if len(ids) == 0 {
		return s.view(session, data), nil
	}

	return s.start(ctx, session, data)
}

func (s *Service) start(ctx context.Context, session domain.Session, data deckData) (SessionView, error) {
	if err := s.repo.StartSession(ctx, session); err != nil {
		return SessionView{}, err
	}

	return s.view(session, data), nil
}

func (s *Service) AnswerInSession(ctx context.Context, in SessionAnswer) (_ SessionView, err error) {
	ctx, span := tracer.Start(ctx, "review.AnswerInSession", trace.WithAttributes(
		attribute.String("mneme.deck_id", in.DeckID.String()),
		attribute.String("mneme.card_id", in.CardID.String()),
		attribute.String("mneme.grade", in.Grade.String()),
	))
	defer func() { telemetry.End(span, err) }()

	if !in.Grade.Valid() {
		return SessionView{}, &domain.ValidationError{Message: "grade must be one of again, hard, good, easy"}
	}

	data, err := s.load(ctx, in.UserID, in.DeckID)
	if err != nil {
		return SessionView{}, err
	}

	session, ok, err := s.current(ctx, in.UserID, in.DeckID, data)
	if err != nil {
		return SessionView{}, err
	}

	current, has := session.Current()
	if !ok || !has {
		return SessionView{}, domain.ErrNoSession
	}

	if current != in.CardID {
		return SessionView{}, domain.ErrNotCurrent
	}

	g, err := s.grade(ctx, in.UserID, in.CardID, in.Grade)
	if err != nil {
		return SessionView{}, err
	}

	next, step, err := session.Advance(in.Grade, s.now())
	if err != nil {
		return SessionView{}, err
	}

	step.LogID = g.entry.ID
	step.Before = g.before
	step.HadState = g.hadState
	step.AfterReviewedAt = g.after.ReviewedAt

	if err := s.repo.RecordStep(ctx, g.after, g.entry, next, step); err != nil {
		return SessionView{}, fmt.Errorf("record review of card %s: %w", in.CardID, err)
	}

	s.count(ctx, g)

	next.Version++
	data.states[in.CardID] = g.after

	return s.view(next, data), nil
}

func (s *Service) Undo(
	ctx context.Context, userID, deckID uuid.UUID, _ *time.Location,
) (_ SessionView, err error) {
	ctx, span := deckSpan(ctx, "review.Undo", deckID)
	defer func() { telemetry.End(span, err) }()

	data, err := s.load(ctx, userID, deckID)
	if err != nil {
		return SessionView{}, err
	}

	session, ok, err := s.current(ctx, userID, deckID, data)
	if err != nil {
		return SessionView{}, err
	}

	if !ok || session.Steps == 0 {
		return SessionView{}, domain.ErrNothingToUndo
	}

	steps, err := s.repo.Steps(ctx, userID, deckID, 1)
	if err != nil {
		return SessionView{}, err
	}

	if len(steps) == 0 {
		return SessionView{}, domain.ErrNothingToUndo
	}

	next, _ := session.Undo(steps[0], s.now()).Keep(data.has)
	if err := s.repo.UndoStep(ctx, next, steps[0]); err != nil {
		return SessionView{}, err
	}

	data, err = s.load(ctx, userID, deckID)
	if err != nil {
		return SessionView{}, err
	}

	next.Version++

	return s.view(next, data), nil
}

func (s *Service) Restart(
	ctx context.Context, userID, deckID uuid.UUID, loc *time.Location,
) (_ SessionView, err error) {
	ctx, span := deckSpan(ctx, "review.Restart", deckID)
	defer func() { telemetry.End(span, err) }()

	if _, err := s.load(ctx, userID, deckID); err != nil {
		return SessionView{}, err
	}

	session, ok, err := s.repo.FindSession(ctx, userID, deckID)
	if err != nil {
		return SessionView{}, err
	}

	if ok {
		steps, err := s.repo.Steps(ctx, userID, deckID, allSteps)
		if err != nil {
			return SessionView{}, err
		}

		if err := s.repo.RevertSession(ctx, userID, deckID, steps); err != nil {
			return SessionView{}, err
		}

		span.SetAttributes(attribute.Int("mneme.reverted", len(steps)))
	}

	if ok && session.Kind == domain.SessionRound {
		data, err := s.load(ctx, userID, deckID)
		if err != nil {
			return SessionView{}, err
		}

		return s.round(ctx, userID, deckID, data)
	}

	return s.Session(ctx, userID, deckID, loc)
}

func (s *Service) Shuffle(
	ctx context.Context, userID, deckID uuid.UUID, _ *time.Location,
) (_ SessionView, err error) {
	ctx, span := deckSpan(ctx, "review.Shuffle", deckID)
	defer func() { telemetry.End(span, err) }()

	data, err := s.load(ctx, userID, deckID)
	if err != nil {
		return SessionView{}, err
	}

	session, ok, err := s.current(ctx, userID, deckID, data)
	if err != nil {
		return SessionView{}, err
	}

	if !ok || session.Finished() {
		return SessionView{}, domain.ErrNoSession
	}

	next := session.Shuffle(rand.Shuffle, s.now())
	if err := s.repo.SaveSession(ctx, next); err != nil {
		return SessionView{}, err
	}

	next.Version++

	return s.view(next, data), nil
}

func (s *Service) view(session domain.Session, data deckData) SessionView {
	v := SessionView{
		Kind: session.Kind, Items: []Item{}, Repeats: len(session.Repeats), Reviewed: session.Reviewed,
		CanUndo: session.Steps > 0,
	}

	pending := 0

	for _, id := range session.Cards {
		if !data.seen(id) {
			pending++
		}

		if session.IsRepeat(id) {
			continue
		}

		if data.seen(id) {
			v.Due++
		} else {
			v.New++
		}
	}

	for _, id := range session.Cards[:min(previewItems, len(session.Cards))] {
		state, ok := data.states[id]
		if !ok {
			state = domain.NewState(session.UserID, id)
		}

		v.Items = append(v.Items, Item{Card: data.byID[id], State: state})
	}

	if session.Kind == domain.SessionDue {
		unseen := 0

		for _, card := range data.cards {
			if !data.seen(card.ID) {
				unseen++
			}
		}

		v.Waiting = max(0, unseen-pending)
	}

	return v
}

func IsSessionConflict(err error) bool {
	return errors.Is(err, domain.ErrNotCurrent) || errors.Is(err, domain.ErrSessionStale) ||
		errors.Is(err, domain.ErrNoSession) || errors.Is(err, domain.ErrNothingToUndo)
}
