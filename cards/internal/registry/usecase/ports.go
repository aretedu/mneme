package usecase

import (
	"context"
	"errors"
	"io"
	"time"
	"uuid"

	"github.com/aretedu/mneme-cards/internal/content"
)

var (
	ErrNotFound      = errors.New("deck not found")
	ErrImageNotFound = errors.New("image not found")
	ErrStorageFull   = errors.New("your library is full: delete files you no longer need to free up space")
)

const (
	MaxPageSize    = 50
	MaxOffset      = 10000
	MaxQueryLength = 100
	PreviewCards   = 500
	MaxAuthorIDs   = 50
)

type Access string

const (
	AccessPublic Access = "public"
	AccessShared Access = "shared"
)

type Origin struct {
	DeckID   uuid.UUID
	AuthorID uuid.UUID
}

type Deck struct {
	ID          uuid.UUID
	OwnerID     uuid.UUID
	Name        string
	Description string
	PublishedAt *time.Time
	Origin      *Origin
	Copies      int
}

type Image struct {
	ID     uuid.UUID
	Width  int
	Height int
}

type Card struct {
	ID      uuid.UUID
	Title   string
	Content string
	Front   content.Document
	Back    content.Document
	Image   *Image
}

type Author struct {
	ID          uuid.UUID
	DisplayName string
	AvatarURL   string
}

type Summary struct {
	Deck         Deck
	Access       Access
	Author       *Author
	OriginAuthor *Author
	Cards        int
}

type Detail struct {
	Summary   Summary
	Cards     []Card
	Truncated bool
}

type ImageInfo struct {
	ContentType string
	Size        int64
}

type Copied struct {
	DeckID uuid.UUID
	Cards  int
}

type Decks interface {
	Public(ctx context.Context, id uuid.UUID) (Deck, error)
	Shared(ctx context.Context, token string) (Deck, error)
	ListPublic(ctx context.Context, query string, limit, offset int) ([]Deck, error)
	CreateCopy(ctx context.Context, userID uuid.UUID, source Deck) (uuid.UUID, error)
	CountCopy(ctx context.Context, sourceID uuid.UUID) error
	Delete(ctx context.Context, userID, deckID uuid.UUID) error
}

type Cards interface {
	List(ctx context.Context, deckID uuid.UUID) ([]Card, error)
	Count(ctx context.Context, deckIDs []uuid.UUID) (map[uuid.UUID]int, error)
	Copy(ctx context.Context, fromDeckID, toUserID, toDeckID uuid.UUID) (int, error)
	OpenImage(ctx context.Context, deckID, cardID uuid.UUID) (io.ReadCloser, ImageInfo, error)
}

type Authors interface {
	Lookup(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]Author, error)
}

type Registry interface {
	Browse(ctx context.Context, query string, limit, offset int) ([]Summary, error)
	Public(ctx context.Context, id uuid.UUID) (Detail, error)
	Shared(ctx context.Context, token string) (Detail, error)
	CopyPublic(ctx context.Context, userID, id uuid.UUID) (Copied, error)
	CopyShared(ctx context.Context, userID uuid.UUID, token string) (Copied, error)
	PublicImage(ctx context.Context, deckID, cardID uuid.UUID) (io.ReadCloser, ImageInfo, error)
	SharedImage(ctx context.Context, token string, cardID uuid.UUID) (io.ReadCloser, ImageInfo, error)
	Authors(ctx context.Context, ids []uuid.UUID) ([]Author, error)
}

type Plugin struct {
	ID          string
	Version     int
	Name        string
	Description string
	Author      string
	Builtin     bool
	Placements  []string
	Installed   bool
}

type Plugins interface {
	Published(ctx context.Context, userID uuid.UUID, query string) ([]Plugin, error)
}
