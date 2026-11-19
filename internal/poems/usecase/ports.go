package usecase

import (
	"context"
	"time"
	"uuid"

	"github.com/aretedu/mneme-poetry/internal/poems/domain"
	"github.com/aretedu/mneme-poetry/internal/verse"
)

type Repository interface {
	Insert(ctx context.Context, p domain.Poem) error
	Get(ctx context.Context, userID, id uuid.UUID) (domain.Poem, error)
	List(ctx context.Context, userID uuid.UUID) ([]domain.Poem, error)
	Count(ctx context.Context, userID uuid.UUID) (int, error)
	Update(ctx context.Context, p domain.Poem, version int) error
	Move(ctx context.Context, userID, id uuid.UUID, folderID *uuid.UUID, at time.Time) error
	Delete(ctx context.Context, userID, id uuid.UUID) error
	DeleteUserPoems(ctx context.Context, userID uuid.UUID) (int, error)
	ListFolders(ctx context.Context, userID uuid.UUID) ([]domain.Folder, error)
	InsertFolder(ctx context.Context, f domain.Folder) error
	UpdateFolder(ctx context.Context, f domain.Folder) error
	DeleteFolder(ctx context.Context, userID, id uuid.UUID) error
	DeleteUserFolders(ctx context.Context, userID uuid.UUID) (int, error)
}

type Stresser interface {
	Apply(ctx context.Context, language, text string) (string, error)
}

type ChangeHook func(ctx context.Context, userID, poemID uuid.UUID, before, after verse.Poem) error

type DeleteHook func(ctx context.Context, userID, poemID uuid.UUID) error

type Clock func() time.Time
