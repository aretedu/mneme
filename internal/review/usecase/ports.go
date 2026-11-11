package usecase

import (
	"context"
	"time"
	"uuid"

	"github.com/dev/anki/internal/review/domain"
)

type Card struct {
	ID      uuid.UUID
	DeckID  uuid.UUID
	Title   string
	Content string
}

type Item struct {
	Card  Card
	State domain.State
}

type Queue struct {
	Items []Item
	Due   int
	New   int
}

type QueueQuery struct {
	DeckID *uuid.UUID
	Limit  int
}

type Review interface {
	Queue(ctx context.Context, userID uuid.UUID, query QueueQuery) (Queue, error)
	Answer(ctx context.Context, userID, cardID uuid.UUID, grade domain.Grade) (domain.State, error)
}

type Cards interface {
	Get(ctx context.Context, userID, cardID uuid.UUID) (Card, error)
	List(ctx context.Context, userID uuid.UUID, deckID *uuid.UUID) ([]Card, error)
}

type Repository interface {
	Find(ctx context.Context, userID, cardID uuid.UUID) (domain.State, bool, error)
	ListByCards(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID) ([]domain.State, error)
	Record(ctx context.Context, state domain.State, entry domain.LogEntry) error
	DeleteByCards(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID) error
}

type Clock func() time.Time
