package usecase

import (
	"context"
	"time"
	"uuid"

	"github.com/aretedu/mneme-cards/internal/cards/domain"
)

type CardInput struct {
	DeckID  uuid.UUID
	Title   string
	Content string
}

type ListFilter struct {
	DeckID *uuid.UUID
}

type Cards interface {
	Create(ctx context.Context, userID uuid.UUID, in CardInput) (domain.Card, error)
	Get(ctx context.Context, userID, id uuid.UUID) (domain.Card, error)
	List(ctx context.Context, userID uuid.UUID, filter ListFilter) ([]domain.Card, error)
	Update(ctx context.Context, userID, id uuid.UUID, in CardInput) (domain.Card, error)
	Delete(ctx context.Context, userID, id uuid.UUID) error
	DeleteByDeck(ctx context.Context, userID, deckID uuid.UUID) error
}

type Repository interface {
	Insert(ctx context.Context, card domain.Card) error
	Get(ctx context.Context, userID, id uuid.UUID) (domain.Card, error)
	List(ctx context.Context, userID uuid.UUID, filter ListFilter) ([]domain.Card, error)
	ListIDsByDeck(ctx context.Context, userID, deckID uuid.UUID) ([]uuid.UUID, error)
	Update(ctx context.Context, card domain.Card) error
	Delete(ctx context.Context, userID, id uuid.UUID) error
	DeleteByDeck(ctx context.Context, userID, deckID uuid.UUID) error
}

type Decks interface {
	Exists(ctx context.Context, userID, deckID uuid.UUID) (bool, error)
}

type DeleteHook func(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID) error

type Clock func() time.Time
