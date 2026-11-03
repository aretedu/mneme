package usecase

import (
	"context"
	"time"
	"uuid"

	"github.com/dev/anki/internal/cards/domain"
)

type CardInput struct {
	Title   string
	Content string
}

type Cards interface {
	Create(ctx context.Context, userID uuid.UUID, in CardInput) (domain.Card, error)
	Get(ctx context.Context, userID, id uuid.UUID) (domain.Card, error)
	List(ctx context.Context, userID uuid.UUID) ([]domain.Card, error)
	Update(ctx context.Context, userID, id uuid.UUID, in CardInput) (domain.Card, error)
	Delete(ctx context.Context, userID, id uuid.UUID) error
}

type Repository interface {
	Insert(ctx context.Context, card domain.Card) error
	Get(ctx context.Context, userID, id uuid.UUID) (domain.Card, error)
	List(ctx context.Context, userID uuid.UUID) ([]domain.Card, error)
	Update(ctx context.Context, card domain.Card) error
	Delete(ctx context.Context, userID, id uuid.UUID) error
}

type Clock func() time.Time
