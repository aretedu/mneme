package usecase

import (
	"context"
	"time"
	"uuid"

	"github.com/aretedu/mneme/internal/cards/decks/domain"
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
	SetVisibility(ctx context.Context, userID, id uuid.UUID, visibility domain.Visibility) (domain.Deck, error)
	RotateShareLink(ctx context.Context, userID, id uuid.UUID) (domain.Deck, error)
	MoveDeck(ctx context.Context, userID, id uuid.UUID, folderID *uuid.UUID) (domain.Deck, error)
	SetAILock(ctx context.Context, userID, id uuid.UUID, locked bool) (domain.Deck, error)
	ListFolders(ctx context.Context, userID uuid.UUID) ([]domain.Folder, error)
	CreateFolder(ctx context.Context, userID uuid.UUID, name string, parentID *uuid.UUID) (domain.Folder, error)
	UpdateFolder(ctx context.Context, userID, id uuid.UUID, name string, parentID *uuid.UUID) (domain.Folder, error)
	DeleteFolder(ctx context.Context, userID, id uuid.UUID) error
}

type Repository interface {
	Insert(ctx context.Context, deck domain.Deck) error
	Get(ctx context.Context, userID, id uuid.UUID) (domain.Deck, error)
	List(ctx context.Context, userID uuid.UUID) ([]domain.Deck, error)
	Update(ctx context.Context, deck domain.Deck) error
	Delete(ctx context.Context, userID, id uuid.UUID) error
	Exists(ctx context.Context, userID, id uuid.UUID) (bool, error)
	GetPublic(ctx context.Context, id uuid.UUID) (domain.Deck, error)
	GetShared(ctx context.Context, token string) (domain.Deck, error)
	ListPublic(ctx context.Context, query string, limit, offset int) ([]domain.Deck, error)
	IncrementCopies(ctx context.Context, id uuid.UUID) error
	MoveDeck(ctx context.Context, userID, deckID uuid.UUID, folderID *uuid.UUID, at time.Time) error
	SetAILock(ctx context.Context, userID, deckID uuid.UUID, locked bool) error
	ListFolders(ctx context.Context, userID uuid.UUID) ([]domain.Folder, error)
	InsertFolder(ctx context.Context, f domain.Folder) error
	UpdateFolder(ctx context.Context, f domain.Folder) error
	DeleteFolder(ctx context.Context, userID, id uuid.UUID) error
	DeleteUserFolders(ctx context.Context, userID uuid.UUID) (int, error)
}

type Secrets func() string

type DeleteHook func(ctx context.Context, userID, deckID uuid.UUID) error

type Clock func() time.Time
