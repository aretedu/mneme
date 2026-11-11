package usecase

import (
	"context"
	"time"
	"uuid"

	"github.com/aretedu/mneme-cards/internal/decks/domain"
)

type DeckInput struct {
	Name        string
	Description string
}

type Decks interface {
	Create(ctx context.Context, userID uuid.UUID, in DeckInput) (domain.Deck, error)
	Get(ctx context.Context, userID, id uuid.UUID) (domain.Deck, error)
	List(ctx context.Context, userID uuid.UUID) ([]domain.Deck, error)
	Update(ctx context.Context, userID, id uuid.UUID, in DeckInput) (domain.Deck, error)
	Delete(ctx context.Context, userID, id uuid.UUID) error
	Exists(ctx context.Context, userID, id uuid.UUID) (bool, error)
}

type Repository interface {
	Insert(ctx context.Context, deck domain.Deck) error
	Get(ctx context.Context, userID, id uuid.UUID) (domain.Deck, error)
	List(ctx context.Context, userID uuid.UUID) ([]domain.Deck, error)
	Update(ctx context.Context, deck domain.Deck) error
	Delete(ctx context.Context, userID, id uuid.UUID) error
	Exists(ctx context.Context, userID, id uuid.UUID) (bool, error)
}

type DeleteHook func(ctx context.Context, userID, deckID uuid.UUID) error

type Clock func() time.Time
