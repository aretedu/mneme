package usecase

import (
	"context"
	"time"
	"uuid"

	"github.com/aretedu/mneme-poetry/internal/recordings/domain"
)

type Poem struct {
	Title      string
	StanzaKeys []string
}

type Poems interface {
	Poem(ctx context.Context, userID, poemID uuid.UUID) (Poem, error)
}

type Files interface {
	Store(ctx context.Context, ownerID uuid.UUID, name, contentType string, data []byte) (uuid.UUID, error)
	Delete(ctx context.Context, ownerID uuid.UUID, fileIDs []uuid.UUID) error
}

type Repository interface {
	Insert(ctx context.Context, r domain.Recording) error
	Get(ctx context.Context, userID, id uuid.UUID) (domain.Recording, error)
	List(ctx context.Context, userID, poemID uuid.UUID) ([]domain.Recording, error)
	Count(ctx context.Context, userID, poemID uuid.UUID) (int, error)
	Delete(ctx context.Context, userID, id uuid.UUID) error
	DeletePoem(ctx context.Context, userID, poemID uuid.UUID) ([]uuid.UUID, error)
	DeleteByFiles(ctx context.Context, userID uuid.UUID, fileIDs []uuid.UUID) (int, error)
	DeleteUser(ctx context.Context, userID uuid.UUID) (int, error)
}

type Clock func() time.Time
