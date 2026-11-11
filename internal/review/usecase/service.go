package usecase

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"
	"uuid"

	"github.com/dev/anki/internal/review/domain"
)

type Service struct {
	repo  Repository
	cards Cards
	clock Clock
}

var _ Review = (*Service)(nil)

func NewService(repo Repository, cards Cards, clock Clock) *Service {
	return &Service{repo: repo, cards: cards, clock: clock}
}

func (s *Service) now() time.Time {
	return s.clock().UTC().Truncate(time.Microsecond)
}

func (s *Service) Queue(ctx context.Context, userID uuid.UUID, query QueueQuery) (Queue, error) {
	if query.Limit <= 0 {
		return Queue{}, &domain.ValidationError{Message: "limit must be positive"}
	}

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

	items := append(due, fresh...)
	return Queue{
		Items: items[:min(query.Limit, len(items))],
		Due:   len(due),
		New:   len(fresh),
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
