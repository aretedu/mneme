package usecase

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"
	"uuid"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	"github.com/aretedu/mneme/internal/cards/review/domain"
	"github.com/aretedu/mneme/kit/telemetry"
)

const instrumentation = "github.com/aretedu/mneme/internal/cards/review"

var (
	tracer  = telemetry.Tracer(instrumentation)
	answers = telemetry.Counter(instrumentation, "mneme.review.answers", "{answer}", "Review answers by grade")
)

type Service struct {
	repo  Repository
	cards Cards
	clock Clock
	opts  Options
}

var _ Review = (*Service)(nil)

func NewService(repo Repository, cards Cards, clock Clock, opts Options) *Service {
	if opts.Algorithm == "" || opts.Algorithm == domain.AlgorithmAuto {
		opts.Algorithm = domain.AlgorithmFSRS
	}

	if opts.Defaults.Algorithm == "" {
		opts.Defaults.Algorithm = domain.AlgorithmAuto
	}

	if opts.Defaults.Retention == 0 {
		opts.Defaults.Retention = domain.DefaultRetention
	}

	return &Service{repo: repo, cards: cards, clock: clock, opts: opts}
}

func (s *Service) now() time.Time {
	return s.clock().UTC().Truncate(time.Microsecond)
}

func (s *Service) Queue(ctx context.Context, userID uuid.UUID, query QueueQuery) (_ Queue, err error) {
	ctx, span := tracer.Start(ctx, "review.Queue")
	defer func() { telemetry.End(span, err) }()

	if query.Limit <= 0 {
		return Queue{}, &domain.ValidationError{Message: "limit must be positive"}
	}

	loc := locationOrUTC(query.Location)

	cards, err := s.cards.List(ctx, userID, query.DeckID)
	if err != nil {
		return Queue{}, fmt.Errorf("list cards: %w", err)
	}

	if len(cards) == 0 {
		return Queue{Items: []Item{}}, nil
	}

	ids := make([]uuid.UUID, 0, len(cards))
	for _, card := range cards {
		ids = append(ids, card.ID)
	}

	states, err := s.repo.ListByCards(ctx, userID, ids)
	if err != nil {
		return Queue{}, fmt.Errorf("list review states: %w", err)
	}

	byCard := make(map[uuid.UUID]domain.State, len(states))
	for _, state := range states {
		byCard[state.CardID] = state
	}

	plan, err := s.plan(ctx, userID, cards, byCard, loc)
	if err != nil {
		return Queue{}, err
	}

	items := slices.Concat(plan.due, plan.fresh)
	span.SetAttributes(
		attribute.Int("mneme.queue.due", len(plan.due)),
		attribute.Int("mneme.queue.new", len(plan.fresh)),
		attribute.Int("mneme.queue.new_total", plan.newTotal),
	)

	return Queue{
		Items:    items[:min(query.Limit, len(items))],
		Due:      len(plan.due),
		New:      len(plan.fresh),
		NewTotal: plan.newTotal,
		Retired:  plan.retired,
	}, nil
}

type duePlan struct {
	due      []Item
	fresh    []Item
	newTotal int
	retired  int
}

func (s *Service) plan(
	ctx context.Context, userID uuid.UUID, cards []Card, byCard map[uuid.UUID]domain.State, loc *time.Location,
) (duePlan, error) {
	now := s.now()
	today := domain.StartOfDay(now, loc)

	var due, fresh, unseen []Item

	retired, recalled := 0, 0

	for _, card := range cards {
		state, ok := byCard[card.ID]
		if !ok {
			fresh = append(fresh, Item{Card: card, State: domain.NewState(userID, card.ID)})
			continue
		}

		if state.IsRetired() {
			retired++

			switch {
			case state.WasRecalledSince(today):
				recalled++
			case !state.ReviewedAt.After(now.Add(-s.opts.RecallAfter)):
				unseen = append(unseen, Item{Card: card, State: state})
			}

			continue
		}

		if state.IsDue(now) {
			due = append(due, Item{Card: card, State: state})
		}
	}

	slices.SortStableFunc(due, func(a, b Item) int {
		return cmp.Compare(a.State.DueAt.UnixMicro(), b.State.DueAt.UnixMicro())
	})
	slices.SortStableFunc(unseen, func(a, b Item) int {
		return cmp.Compare(a.State.ReviewedAt.UnixMicro(), b.State.ReviewedAt.UnixMicro())
	})
	due = append(due, unseen[:min(len(unseen), max(0, s.opts.RecallsPerDay-recalled))]...)

	newTotal := len(fresh)
	if len(fresh) > 0 {
		ids := make([]uuid.UUID, 0, len(cards))
		for _, card := range cards {
			ids = append(ids, card.ID)
		}

		introduced, err := s.repo.CountIntroduced(ctx, userID, ids, today)
		if err != nil {
			return duePlan{}, fmt.Errorf("count new cards introduced today: %w", err)
		}

		fresh = fresh[:min(len(fresh), max(0, s.opts.NewPerDay-introduced))]
	}

	return duePlan{due: due, fresh: fresh, newTotal: newTotal, retired: retired}, nil
}

func (s *Service) Answer(
	ctx context.Context, userID, cardID uuid.UUID, grade domain.Grade,
) (_ domain.State, err error) {
	ctx, span := tracer.Start(ctx, "review.Answer", trace.WithAttributes(
		attribute.String("mneme.card_id", cardID.String()),
		attribute.String("mneme.grade", grade.String()),
	))
	defer func() { telemetry.End(span, err) }()

	g, err := s.grade(ctx, userID, cardID, grade)
	if err != nil {
		return domain.State{}, err
	}

	if err := s.repo.Record(ctx, g.after, g.entry); err != nil {
		return domain.State{}, fmt.Errorf("record review of card %s: %w", cardID, err)
	}

	s.count(ctx, g)
	span.SetAttributes(attribute.Int("mneme.interval_days", g.after.IntervalDays))

	return g.after, nil
}

type graded struct {
	before    domain.State
	hadState  bool
	after     domain.State
	entry     domain.LogEntry
	algorithm domain.Algorithm
}

func (s *Service) grade(ctx context.Context, userID, cardID uuid.UUID, grade domain.Grade) (graded, error) {
	card, err := s.cards.Get(ctx, userID, cardID)
	if err != nil {
		return graded{}, fmt.Errorf("get card %s: %w", cardID, err)
	}

	settings, err := s.Settings(ctx, userID, card.DeckID)
	if err != nil {
		return graded{}, err
	}

	effective := settings.Settings.Resolve(s.opts.Algorithm)

	state, ok, err := s.repo.Find(ctx, userID, cardID)
	if err != nil {
		return graded{}, fmt.Errorf("find review state of card %s: %w", cardID, err)
	}

	if !ok {
		state = domain.NewState(userID, cardID)
	}

	after, err := domain.Review(state, grade, s.now(), effective)
	if err != nil {
		return graded{}, err
	}

	return graded{
		before:    state,
		hadState:  ok,
		after:     after,
		entry:     domain.NewLogEntry(uuid.NewV7(), state, after, grade, effective.Algorithm),
		algorithm: effective.Algorithm,
	}, nil
}

func (s *Service) count(ctx context.Context, g graded) {
	answers.Add(ctx, 1, metric.WithAttributes(
		attribute.String("mneme.grade", g.entry.Grade.String()),
		attribute.String("mneme.algorithm", string(g.algorithm)),
		attribute.Bool("mneme.retired", g.after.IsRetired()),
		attribute.Bool("mneme.new", g.entry.WasNew),
	))
}

func (s *Service) Stats(ctx context.Context, userID uuid.UUID, query StatsQuery) (_ Stats, err error) {
	ctx, span := tracer.Start(ctx, "review.Stats")
	defer func() { telemetry.End(span, err) }()

	if query.Days < 1 {
		return Stats{}, &domain.ValidationError{Message: "days must be positive"}
	}

	loc := locationOrUTC(query.Location)

	var cardIDs []uuid.UUID

	if query.DeckID != nil {
		cards, err := s.cards.List(ctx, userID, query.DeckID)
		if err != nil {
			return Stats{}, fmt.Errorf("list cards: %w", err)
		}

		cardIDs = make([]uuid.UUID, 0, len(cards))
		for _, card := range cards {
			cardIDs = append(cardIDs, card.ID)
		}
	}

	today := domain.StartOfDay(s.now(), loc)
	y, m, d := today.Date()
	since := time.Date(y, m, d-query.Days+1, 0, 0, 0, 0, loc)

	recorded, err := s.repo.Daily(ctx, userID, cardIDs, since, loc)
	if err != nil {
		return Stats{}, fmt.Errorf("load daily review stats: %w", err)
	}

	byDay := make(map[string]domain.DayStats, len(recorded))
	for _, day := range recorded {
		byDay[day.Day.Format(time.DateOnly)] = day
	}

	days := make([]domain.DayStats, 0, query.Days)
	for i := range query.Days {
		day := time.Date(y, m, d-query.Days+1+i, 0, 0, 0, 0, loc)

		stats, ok := byDay[day.Format(time.DateOnly)]
		if !ok {
			stats = domain.DayStats{}
		}

		stats.Day = day
		days = append(days, stats)
	}

	retention, ok := domain.Retention(days)

	return Stats{Days: days, Today: days[len(days)-1], Retention: retention, HasRetention: ok}, nil
}

func (s *Service) States(ctx context.Context, userID uuid.UUID, deckID *uuid.UUID) (_ []domain.State, err error) {
	ctx, span := tracer.Start(ctx, "review.States")
	defer func() { telemetry.End(span, err) }()

	cards, err := s.cards.List(ctx, userID, deckID)
	if err != nil {
		return nil, fmt.Errorf("list cards: %w", err)
	}

	if len(cards) == 0 {
		return []domain.State{}, nil
	}

	ids := make([]uuid.UUID, 0, len(cards))
	for _, card := range cards {
		ids = append(ids, card.ID)
	}

	states, err := s.repo.ListByCards(ctx, userID, ids)
	if err != nil {
		return nil, fmt.Errorf("list review states: %w", err)
	}

	return states, nil
}

func (s *Service) Restore(ctx context.Context, userID, cardID uuid.UUID) (_ domain.State, err error) {
	ctx, span := tracer.Start(ctx, "review.Restore",
		trace.WithAttributes(attribute.String("mneme.card_id", cardID.String())))
	defer func() { telemetry.End(span, err) }()

	if _, err := s.cards.Get(ctx, userID, cardID); err != nil {
		return domain.State{}, fmt.Errorf("get card %s: %w", cardID, err)
	}

	if _, err := s.repo.Restore(ctx, userID, cardID); err != nil {
		return domain.State{}, err
	}

	state, ok, err := s.repo.Find(ctx, userID, cardID)
	if err != nil {
		return domain.State{}, fmt.Errorf("find review state of card %s: %w", cardID, err)
	}

	if !ok {
		return domain.NewState(userID, cardID), nil
	}

	return state, nil
}

func (s *Service) Settings(ctx context.Context, userID, deckID uuid.UUID) (DeckSettings, error) {
	stored, ok, err := s.repo.Settings(ctx, userID, deckID)
	if err != nil {
		return DeckSettings{}, err
	}

	if !ok {
		stored = s.opts.Defaults
	}

	return DeckSettings{Settings: stored, Effective: stored.Resolve(s.opts.Algorithm).Algorithm, Custom: ok}, nil
}

func (s *Service) SaveSettings(
	ctx context.Context, userID, deckID uuid.UUID, settings domain.Settings,
) (_ DeckSettings, err error) {
	ctx, span := tracer.Start(ctx, "review.SaveSettings",
		trace.WithAttributes(attribute.String("mneme.algorithm", string(settings.Algorithm))))
	defer func() { telemetry.End(span, err) }()

	if err := settings.Validate(); err != nil {
		return DeckSettings{}, err
	}

	exists, err := s.cards.DeckExists(ctx, userID, deckID)
	if err != nil {
		return DeckSettings{}, fmt.Errorf("check deck %s: %w", deckID, err)
	}

	if !exists {
		return DeckSettings{}, domain.ErrDeckNotFound
	}

	if err := s.repo.SaveSettings(ctx, userID, deckID, settings, s.now()); err != nil {
		return DeckSettings{}, err
	}

	return DeckSettings{Settings: settings, Effective: settings.Resolve(s.opts.Algorithm).Algorithm, Custom: true}, nil
}

func (s *Service) CopySettings(ctx context.Context, userID, fromDeckID, toDeckID uuid.UUID) error {
	stored, ok, err := s.repo.Settings(ctx, userID, fromDeckID)
	if err != nil || !ok {
		return err
	}

	return s.repo.SaveSettings(ctx, userID, toDeckID, stored, s.now())
}

func (s *Service) ForgetDeck(ctx context.Context, userID, deckID uuid.UUID) error {
	if err := s.repo.DeleteSession(ctx, userID, deckID); err != nil {
		return err
	}

	return s.repo.DeleteSettings(ctx, userID, deckID)
}

func locationOrUTC(loc *time.Location) *time.Location {
	if loc == nil {
		return time.UTC
	}

	return loc
}

func (s *Service) Forget(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID) (err error) {
	if len(cardIDs) == 0 {
		return nil
	}

	ctx, span := tracer.Start(ctx, "review.Forget", trace.WithAttributes(attribute.Int("mneme.cards", len(cardIDs))))
	defer func() { telemetry.End(span, err) }()

	if err := s.repo.DeleteByCards(ctx, userID, cardIDs); err != nil {
		return fmt.Errorf("delete review history: %w", err)
	}

	slog.DebugContext(ctx, "review history deleted", "cards", len(cardIDs))

	return nil
}

const (
	maxLogLimit = 500
	summaryDays = 30
	hoursPerDay = 24
)

func (s *Service) Log(ctx context.Context, userID uuid.UUID, before time.Time, limit int) ([]domain.LogEntry, error) {
	if before.IsZero() {
		before = s.now().Add(time.Hour)
	}

	if limit <= 0 || limit > maxLogLimit {
		limit = maxLogLimit
	}

	return s.repo.Log(ctx, userID, before, limit)
}

func (s *Service) Summary(ctx context.Context, userID uuid.UUID) (Summary, error) {
	total, last, err := s.repo.Totals(ctx, userID)
	if err != nil {
		return Summary{}, err
	}

	since := s.now().Add(-summaryDays * hoursPerDay * time.Hour)

	daily, err := s.repo.Daily(ctx, userID, nil, since, time.UTC)
	if err != nil {
		return Summary{}, err
	}

	return Summary{Total: total, LastReviewAt: last, Daily: daily}, nil
}
