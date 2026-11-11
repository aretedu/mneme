package usecase

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"
	"uuid"

	"github.com/dev/mneme/internal/review/domain"
)

type Service struct {
	repo      Repository
	cards     Cards
	clock     Clock
	newPerDay int
}

var _ Review = (*Service)(nil)

func NewService(repo Repository, cards Cards, clock Clock, newPerDay int) *Service {
	return &Service{repo: repo, cards: cards, clock: clock, newPerDay: newPerDay}
}

func (s *Service) now() time.Time {
	return s.clock().UTC().Truncate(time.Microsecond)
}

func (s *Service) Queue(ctx context.Context, userID uuid.UUID, query QueueQuery) (Queue, error) {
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

	now := s.now()
	var due, fresh []Item
	for _, card := range cards {
		state, ok := byCard[card.ID]
		if !ok {
			fresh = append(fresh, Item{Card: card, State: domain.NewState(userID, card.ID)})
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
		fresh = fresh[:min(len(fresh), max(0, s.newPerDay-introduced))]
	}

	items := append(due, fresh...)
	return Queue{
		Items:    items[:min(query.Limit, len(items))],
		Due:      len(due),
		New:      len(fresh),
		NewTotal: newTotal,
	}, nil
}

func (s *Service) Answer(ctx context.Context, userID, cardID uuid.UUID, grade domain.Grade) (domain.State, error) {
	if _, err := s.cards.Get(ctx, userID, cardID); err != nil {
		return domain.State{}, fmt.Errorf("get card %s: %w", cardID, err)
	}

	state, ok, err := s.repo.Find(ctx, userID, cardID)
	if err != nil {
		return domain.State{}, fmt.Errorf("find review state of card %s: %w", cardID, err)
	}
	if !ok {
		state = domain.NewState(userID, cardID)
	}

	before := state
	if err := state.Answer(grade, s.now()); err != nil {
		return domain.State{}, err
	}
	entry := domain.NewLogEntry(uuid.NewV7(), before, state, grade)
	if err := s.repo.Record(ctx, state, entry); err != nil {
		return domain.State{}, fmt.Errorf("record review of card %s: %w", cardID, err)
	}
	return state, nil
}

func (s *Service) Stats(ctx context.Context, userID uuid.UUID, query StatsQuery) (Stats, error) {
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

func locationOrUTC(loc *time.Location) *time.Location {
	if loc == nil {
		return time.UTC
	}
	return loc
}

func (s *Service) Forget(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID) error {
	if len(cardIDs) == 0 {
		return nil
	}
	if err := s.repo.DeleteByCards(ctx, userID, cardIDs); err != nil {
		return fmt.Errorf("delete review history: %w", err)
	}
	slog.DebugContext(ctx, "review history deleted", "cards", len(cardIDs))
	return nil
}
