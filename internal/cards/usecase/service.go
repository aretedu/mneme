package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"time"
	"uuid"

	"github.com/dev/mneme/internal/cards/domain"
)

type Service struct {
	repo        Repository
	decks       Decks
	clock       Clock
	deleteHooks []DeleteHook
}

var _ Cards = (*Service)(nil)

func NewService(repo Repository, decks Decks, clock Clock) *Service {
	return &Service{repo: repo, decks: decks, clock: clock}
}

func (s *Service) OnDelete(hook DeleteHook) {
	s.deleteHooks = append(s.deleteHooks, hook)
}

func (s *Service) now() time.Time {
	return s.clock().UTC().Truncate(time.Microsecond)
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, in CardInput) (domain.Card, error) {
	card, err := domain.NewCard(uuid.NewV7(), userID, in.DeckID, in.Title, in.Content, s.now())
	if err != nil {
		return domain.Card{}, err
	}
	if err := s.requireDeck(ctx, userID, card.DeckID); err != nil {
		return domain.Card{}, err
	}

	if err := s.repo.Insert(ctx, card); err != nil {
		return domain.Card{}, fmt.Errorf("insert card: %w", err)
	}
	return card, nil
}

func (s *Service) Get(ctx context.Context, userID, id uuid.UUID) (domain.Card, error) {
	card, err := s.repo.Get(ctx, userID, id)
	if err != nil {
		return domain.Card{}, fmt.Errorf("get card %s: %w", id, err)
	}
	return card, nil
}

func (s *Service) List(ctx context.Context, userID uuid.UUID, filter ListFilter) ([]domain.Card, error) {
	cards, err := s.repo.List(ctx, userID, filter)
	if err != nil {
		return nil, fmt.Errorf("list cards: %w", err)
	}
	return cards, nil
}

func (s *Service) Update(ctx context.Context, userID, id uuid.UUID, in CardInput) (domain.Card, error) {
	card, err := s.repo.Get(ctx, userID, id)
	if err != nil {
		return domain.Card{}, fmt.Errorf("get card %s: %w", id, err)
	}
	previousDeck := card.DeckID

	if err := card.Edit(in.DeckID, in.Title, in.Content, s.now()); err != nil {
		return domain.Card{}, err
	}
	if card.DeckID != previousDeck {
		if err := s.requireDeck(ctx, userID, card.DeckID); err != nil {
			return domain.Card{}, err
		}
	}

	if err := s.repo.Update(ctx, card); err != nil {
		return domain.Card{}, fmt.Errorf("update card %s: %w", id, err)
	}
	return card, nil
}

func (s *Service) Delete(ctx context.Context, userID, id uuid.UUID) error {
	if err := s.runDeleteHooks(ctx, userID, []uuid.UUID{id}); err != nil {
		return err
	}
	if err := s.repo.Delete(ctx, userID, id); err != nil {
		return fmt.Errorf("delete card %s: %w", id, err)
	}
	slog.InfoContext(ctx, "card deleted", "card_id", id.String())
	return nil
}

func (s *Service) DeleteByDeck(ctx context.Context, userID, deckID uuid.UUID) error {
	ids, err := s.repo.ListIDsByDeck(ctx, userID, deckID)
	if err != nil {
		return fmt.Errorf("list cards of deck %s: %w", deckID, err)
	}
	if len(ids) == 0 {
		return nil
	}
	if err := s.runDeleteHooks(ctx, userID, ids); err != nil {
		return err
	}
	if err := s.repo.DeleteByDeck(ctx, userID, deckID); err != nil {
		return fmt.Errorf("delete cards of deck %s: %w", deckID, err)
	}
	slog.InfoContext(ctx, "deck cards deleted", "deck_id", deckID.String(), "cards", len(ids))
	return nil
}

func (s *Service) requireDeck(ctx context.Context, userID, deckID uuid.UUID) error {
	ok, err := s.decks.Exists(ctx, userID, deckID)
	if err != nil {
		return fmt.Errorf("check deck %s: %w", deckID, err)
	}
	if !ok {
		return &domain.ValidationError{Message: "deck not found"}
	}
	return nil
}

func (s *Service) runDeleteHooks(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) error {
	for _, hook := range s.deleteHooks {
		if err := hook(ctx, userID, ids); err != nil {
			return fmt.Errorf("release cards: %w", err)
		}
	}
	return nil
}
