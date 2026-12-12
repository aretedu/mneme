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

	"github.com/aretedu/mneme-cards/internal/review/domain"
	"github.com/aretedu/mneme-kit/telemetry"
)

const instrumentation = "github.com/aretedu/mneme-cards/internal/review"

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

	if query.Mode == QueueStale {
		return staleQueue(cards, byCard, query.Limit), nil
	}

	now := s.now()

	var due, fresh []Item
	retired := 0

	for _, card := range cards {
		state, ok := byCard[card.ID]
		if !ok {
			fresh = append(fresh, Item{Card: card, State: domain.NewState(userID, card.ID)})
			continue
		}

		if state.IsRetired() {
			retired++
			continue
		}

		if state.IsDue(now) {
			due = append(due, Item{Card: card, State: state})
		}
	}

	slices.SortStableFunc(due, func(a, b Item) int {
		return cmp.Compare(a.State.DueAt.UnixMicro(), b.State.DueAt.UnixMicro())
	})

	newTotal := len(fresh)
	if len(fresh) > 0 {
		introduced, err := s.repo.CountIntroduced(ctx, userID, ids, domain.StartOfDay(now, loc))
		if err != nil {
			return Queue{}, fmt.Errorf("count new cards introduced today: %w", err)
		}

		fresh = fresh[:min(len(fresh), max(0, s.opts.NewPerDay-introduced))]
	}

	items := slices.Concat(due, fresh)
	span.SetAttributes(
		attribute.Int("mneme.queue.due", len(due)),
		attribute.Int("mneme.queue.new", len(fresh)),
		attribute.Int("mneme.queue.new_total", newTotal),
	)

	return Queue{
		Items:    items[:min(query.Limit, len(items))],
		Due:      len(due),
		New:      len(fresh),
		NewTotal: newTotal,
		Retired:  retired,
	}, nil
}

func staleQueue(cards []Card, byCard map[uuid.UUID]domain.State, limit int) Queue {
	items := make([]Item, 0, len(byCard))
	for _, card := range cards {
		if state, ok := byCard[card.ID]; ok && !state.IsNew() {
			items = append(items, Item{Card: card, State: state})
		}
	}

	slices.SortStableFunc(items, func(a, b Item) int {
		if c := cmp.Compare(a.State.ReviewedAt.UnixMicro(), b.State.ReviewedAt.UnixMicro()); c != 0 {
			return c
		}

		return cmp.Compare(a.State.Reviews, b.State.Reviews)
	})
	retired := 0

	for _, item := range items {
		if item.State.IsRetired() {
			retired++
		}
	}

	return Queue{Items: items[:min(limit, len(items))], Due: len(items), Retired: retired}
}

func (s *Service) Answer(
	ctx context.Context, userID, cardID uuid.UUID, grade domain.Grade,
) (_ domain.State, err error) {
	ctx, span := tracer.Start(ctx, "review.Answer", trace.WithAttributes(
		attribute.String("mneme.card_id", cardID.String()),
		attribute.String("mneme.grade", grade.String()),
	))
	defer func() { telemetry.End(span, err) }()

	card, err := s.cards.Get(ctx, userID, cardID)
	if err != nil {
		return domain.State{}, fmt.Errorf("get card %s: %w", cardID, err)
	}

	settings, err := s.Settings(ctx, userID, card.DeckID)
	if err != nil {
		return domain.State{}, err
	}

	effective := settings.Settings.Resolve(s.opts.Algorithm)

	state, ok, err := s.repo.Find(ctx, userID, cardID)
	if err != nil {
		return domain.State{}, fmt.Errorf("find review state of card %s: %w", cardID, err)
	}

	if !ok {
		state = domain.NewState(userID, cardID)
	}

	before := state

	state, err = domain.Review(state, grade, s.now(), effective)
	if err != nil {
		return domain.State{}, err
	}

	entry := domain.NewLogEntry(uuid.NewV7(), before, state, grade, effective.Algorithm)
	if err := s.repo.Record(ctx, state, entry); err != nil {
		return domain.State{}, fmt.Errorf("record review of card %s: %w", cardID, err)
	}

	answers.Add(ctx, 1, metric.WithAttributes(
		attribute.String("mneme.grade", grade.String()),
		attribute.String("mneme.algorithm", string(effective.Algorithm)),
		attribute.Bool("mneme.retired", state.IsRetired()),
		attribute.Bool("mneme.new", entry.WasNew),
	))
	span.SetAttributes(attribute.Int("mneme.interval_days", state.IntervalDays))

	return state, nil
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

func (s *Service) ForgetDeck(ctx context.Context, userID, deckID uuid.UUID) error {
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
