package usecase

import (
	"context"
	"time"
	"uuid"

	"github.com/aretedu/mneme-cards/internal/content"
	"github.com/aretedu/mneme-cards/internal/review/domain"
)

type Card struct {
	ID      uuid.UUID
	DeckID  uuid.UUID
	Title   string
	Content string
	Front   content.Document
	Back    content.Document
	Image   *CardImage
}

type CardImage struct {
	URL    string
	Width  int
	Height int
}

type Item struct {
	Card  Card
	State domain.State
}

type Queue struct {
	Items    []Item
	Due      int
	New      int
	NewTotal int
}

type QueueQuery struct {
	DeckID   *uuid.UUID
	Limit    int
	Location *time.Location
}

type StatsQuery struct {
	DeckID   *uuid.UUID
	Days     int
	Location *time.Location
}

type Stats struct {
	Days         []domain.DayStats
	Today        domain.DayStats
	Retention    float64
	HasRetention bool
}

type Review interface {
	Queue(ctx context.Context, userID uuid.UUID, query QueueQuery) (Queue, error)
	Answer(ctx context.Context, userID, cardID uuid.UUID, grade domain.Grade) (domain.State, error)
	Stats(ctx context.Context, userID uuid.UUID, query StatsQuery) (Stats, error)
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
	CountIntroduced(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID, since time.Time) (int, error)
	Daily(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID, since time.Time, loc *time.Location) ([]domain.DayStats, error)
}

type Clock func() time.Time
