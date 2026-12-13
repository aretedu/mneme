package usecase

import (
	"context"
	"time"
	"uuid"

	"github.com/aretedu/mneme-poetry/internal/learning/domain"
)

type Poems interface {
	Stanzas(ctx context.Context, userID, poemID uuid.UUID) ([]domain.Stanza, error)
}

type Answer struct {
	Grade      domain.Grade
	Stage      string
	AnsweredAt time.Time
}

type Repository interface {
	ListPoem(ctx context.Context, userID, poemID uuid.UUID) ([]domain.Progress, error)
	ListUser(ctx context.Context, userID uuid.UUID) ([]domain.Progress, error)
	Answer(
		ctx context.Context, userID, poemID uuid.UUID, key string, apply func(*domain.Progress) (Answer, error),
	) (domain.Progress, error)
	DeleteStale(ctx context.Context, userID, poemID uuid.UUID, keep []string) (int, error)
	DeletePoem(ctx context.Context, userID, poemID uuid.UUID) (int, error)
	DeleteUser(ctx context.Context, userID uuid.UUID) (int, error)
}

type Clock func() time.Time
