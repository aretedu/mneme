package usecase

import (
	"context"
	"io"
	"time"
	"uuid"

	"github.com/aretedu/mneme/internal/cards/cards/domain"
	"github.com/aretedu/mneme/internal/cards/content"
)

type CardInput struct {
	DeckID  uuid.UUID
	Title   string
	Content string
	Front   *content.Document
	Back    *content.Document
}

func (in CardInput) Rich() bool {
	return in.Front != nil || in.Back != nil
}

func (in CardInput) Sides() domain.Sides {
	sides := domain.Sides{Front: content.FromText(in.Title), Back: content.FromText(in.Content)}
	if in.Front != nil {
		sides.Front = *in.Front
	}

	if in.Back != nil {
		sides.Back = *in.Back
	}

	return sides
}

type ListFilter struct {
	DeckID *uuid.UUID
}

type NewCard struct {
	Title   string
	Content string
	Front   *content.Document
	Back    *content.Document
	Image   *Picture
}

type CardEdit struct {
	ID      uuid.UUID
	Title   string
	Content string
	Front   *content.Document
	Back    *content.Document
}

type CardPicture struct {
	CardID  uuid.UUID
	Picture Picture
}

type DeckChanges struct {
	Create     []NewCard
	Update     []CardEdit
	Delete     []uuid.UUID
	DropImages []uuid.UUID
	Images     []CardPicture
}

type Picture struct {
	Data        []byte
	ContentType string
	Width       int
	Height      int
}

type Cards interface {
	Create(ctx context.Context, userID uuid.UUID, in CardInput) (domain.Card, error)
	Get(ctx context.Context, userID, id uuid.UUID) (domain.Card, error)
	List(ctx context.Context, userID uuid.UUID, filter ListFilter) ([]domain.Card, error)
	Update(ctx context.Context, userID, id uuid.UUID, in CardInput) (domain.Card, error)
	Delete(ctx context.Context, userID, id uuid.UUID) error
	DeleteByDeck(ctx context.Context, userID, deckID uuid.UUID) error
	SetImage(ctx context.Context, userID, cardID uuid.UUID, r io.Reader) (domain.Card, error)
	RemoveImage(ctx context.Context, userID, cardID uuid.UUID) error
	OpenImage(ctx context.Context, userID, cardID uuid.UUID) (io.ReadCloser, domain.Image, error)
	ReleaseFiles(ctx context.Context, userID uuid.UUID, fileIDs []uuid.UUID) (int, error)
	ApplyDeck(ctx context.Context, userID, deckID uuid.UUID, changes DeckChanges) error
}

type Repository interface {
	Insert(ctx context.Context, card domain.Card) error
	Get(ctx context.Context, userID, id uuid.UUID) (domain.Card, error)
	List(ctx context.Context, userID uuid.UUID, filter ListFilter) ([]domain.Card, error)
	ListIDsByDeck(ctx context.Context, userID, deckID uuid.UUID) ([]uuid.UUID, error)
	Update(ctx context.Context, card domain.Card) error
	MoveToDeck(
		ctx context.Context, userID, fromDeckID, toDeckID uuid.UUID, cardIDs []uuid.UUID, at time.Time,
	) (int, error)
	Delete(ctx context.Context, userID, id uuid.UUID) error
	DeleteByDeck(ctx context.Context, userID, deckID uuid.UUID) error
	GetInDeck(ctx context.Context, deckID, cardID uuid.UUID) (domain.Card, error)
	ListDeck(ctx context.Context, deckID uuid.UUID) ([]domain.Card, error)
	CountByDecks(ctx context.Context, deckIDs []uuid.UUID) (map[uuid.UUID]int, error)
	ReplaceImage(ctx context.Context, image domain.Image) (*domain.Image, error)
	RemoveImage(ctx context.Context, userID, cardID uuid.UUID) (domain.Image, error)
	ImageFilesByDeck(ctx context.Context, userID, deckID uuid.UUID) ([]uuid.UUID, error)
	ReleaseFiles(ctx context.Context, userID uuid.UUID, fileIDs []uuid.UUID) (int, error)
	ImagesOf(ctx context.Context, cardIDs []uuid.UUID) ([]domain.Image, error)
	InsertMany(ctx context.Context, cards []domain.Card) error
	ApplyDeck(ctx context.Context, userID uuid.UUID, change DeckChange) ([]uuid.UUID, error)
}

type DeckChange struct {
	Inserts    []domain.Card
	Updates    []domain.Card
	Deletes    []uuid.UUID
	DropImages []uuid.UUID
	Images     []domain.Image
}

type Files interface {
	Store(ctx context.Context, ownerID uuid.UUID, name string, picture Picture) (uuid.UUID, error)
	Open(ctx context.Context, ownerID, fileID uuid.UUID) (io.ReadCloser, error)
	Copy(ctx context.Context, ownerID, fileID, newOwnerID uuid.UUID, name string) (uuid.UUID, error)
	Delete(ctx context.Context, ownerID uuid.UUID, fileIDs []uuid.UUID) error
}

type ImageProcessor interface {
	Normalize(r io.Reader) (Picture, error)
}

type Decks interface {
	Exists(ctx context.Context, userID, deckID uuid.UUID) (bool, error)
}

type DeleteHook func(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID) error

type Clock func() time.Time
