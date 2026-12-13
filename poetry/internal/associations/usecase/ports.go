package usecase

import (
	"context"
	"time"
	"uuid"

	"github.com/aretedu/mneme-poetry/internal/associations/domain"
	"github.com/aretedu/mneme-poetry/internal/verse"
)

type Poems interface {
	Lines(ctx context.Context, userID, poemID uuid.UUID) ([]verse.Line, error)
}

type Repository interface {
	Insert(ctx context.Context, a domain.Association) error
	Get(ctx context.Context, userID, id uuid.UUID) (domain.Association, error)
	List(ctx context.Context, userID, poemID uuid.UUID) ([]domain.Association, error)
	Count(ctx context.Context, userID, poemID uuid.UUID) (int, error)
	Update(ctx context.Context, a domain.Association) error
	Delete(ctx context.Context, userID, id uuid.UUID) error
	DeletePoem(ctx context.Context, userID, poemID uuid.UUID) (int, error)
	DeleteUser(ctx context.Context, userID uuid.UUID) (int, error)
}

type Clock func() time.Time
