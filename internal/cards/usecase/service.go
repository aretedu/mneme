package usecase

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"github.com/dev/anki/internal/cards/domain"
)

type Service struct {
	repo  Repository
	clock Clock
}

var _ Cards = (*Service)(nil)

func NewService(repo Repository, clock Clock) *Service {
	return &Service{repo: repo, clock: clock}
}

func (s *Service) now() time.Time {
	return s.clock().UTC().Truncate(time.Microsecond)
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, in CardInput) (domain.Card, error) {
	card, err := domain.NewCard(uuid.NewV7(), userID, in.Title, in.Content, s.now())
	if err != nil {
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

func (s *Service) List(ctx context.Context, userID uuid.UUID) ([]domain.Card, error) {
	cards, err := s.repo.List(ctx, userID)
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

	if err := card.Edit(in.Title, in.Content, s.now()); err != nil {
		return domain.Card{}, err
	}

	if err := s.repo.Update(ctx, card); err != nil {
		return domain.Card{}, fmt.Errorf("update card %s: %w", id, err)
	}
	return card, nil
}

func (s *Service) Delete(ctx context.Context, userID, id uuid.UUID) error {
	if err := s.repo.Delete(ctx, userID, id); err != nil {
		return fmt.Errorf("delete card %s: %w", id, err)
	}
	return nil
}
