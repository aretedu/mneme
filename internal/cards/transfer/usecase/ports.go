package usecase

import (
	"context"
	"errors"
	"io"
	"uuid"

	"github.com/aretedu/mneme/internal/cards/content"
)

var (
	ErrNotFound    = errors.New("deck not found")
	ErrBusy        = errors.New("too many imports right now, try again in a moment")
	ErrStale       = errors.New("the deck changed since you opened it; reload it and apply your edits again")
	ErrNoVersion   = errors.New("If-Match with the document version is required")
	ErrStorageFull = errors.New("your library is full: delete files you no longer need to free up space")
)

type ImageProblemError struct {
	Message string
}

func (e *ImageProblemError) Error() string {
	return e.Message
}

type Deck struct {
	ID          uuid.UUID
	Name        string
	Description string
	FolderID    *uuid.UUID
	Locked      bool
}

type SplitError struct {
	Message string
}

func (e *SplitError) Error() string {
	return e.Message
}

type Card struct {
	ID        uuid.UUID
	Title     string
	Content   string
	Front     content.Document
	Back      content.Document
	ImageType string
	ImageFile uuid.UUID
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

type Changes struct {
	Create     []NewCard
	Update     []CardEdit
	Delete     []uuid.UUID
	DropImages []uuid.UUID
	Images     []CardPicture
}

type PlanCard struct {
	ID       uuid.UUID
	Question string
}

type Plan struct {
	Renamed            bool
	DescriptionChanged bool
	Created            int
	Updated            int
	Deleted            []PlanCard
	ImagesRemoved      int
	ImagesAdded        int
	Unchanged          int
}

func (p Plan) Empty() bool {
	return !p.Renamed && !p.DescriptionChanged && p.Created == 0 && p.Updated == 0 && len(p.Deleted) == 0 &&
		p.ImagesRemoved == 0 && p.ImagesAdded == 0
}

func (p Plan) TouchesCards() bool {
	return p.Created+p.Updated+len(p.Deleted)+p.ImagesRemoved+p.ImagesAdded > 0
}

type Document struct {
	Body    []byte
	Version string
}

type Picture struct {
	Data        []byte
	ContentType string
	Width       int
	Height      int
}

type NewCard struct {
	Title   string
	Content string
	Front   *content.Document
	Back    *content.Document
	Image   *Picture
}

type ImportOptions struct {
	DeckID   *uuid.UUID
	FolderID *uuid.UUID
	Name     string
}

type Imported struct {
	DeckID  uuid.UUID
	Cards   int
	Created bool
}

type Export struct {
	Filename    string
	ContentType string
	Write       func(w io.Writer) error
}

type Decks interface {
	Get(ctx context.Context, userID, deckID uuid.UUID) (Deck, error)
	Create(ctx context.Context, userID uuid.UUID, name, description string, folderID *uuid.UUID) (Deck, error)
	Delete(ctx context.Context, userID, deckID uuid.UUID) error
	Update(ctx context.Context, userID, deckID uuid.UUID, name, description string) (Deck, error)
	SetAILock(ctx context.Context, userID, deckID uuid.UUID, locked bool) error
}

type ReviewSettings interface {
	Copy(ctx context.Context, userID, fromDeckID, toDeckID uuid.UUID) error
}

type Cards interface {
	List(ctx context.Context, userID, deckID uuid.UUID) ([]Card, error)
	CreateMany(ctx context.Context, userID, deckID uuid.UUID, cards []NewCard) (int, error)
	Apply(ctx context.Context, userID, deckID uuid.UUID, changes Changes) error
	Move(ctx context.Context, userID, fromDeckID, toDeckID uuid.UUID, cardIDs []uuid.UUID) (int, error)
}

type Images interface {
	Normalize(r io.Reader) (Picture, error)
	OpenLibrary(ctx context.Context, userID, fileID uuid.UUID) (io.ReadCloser, error)
	Download(ctx context.Context, url string) ([]byte, error)
}

type Transfer interface {
	Import(ctx context.Context, userID uuid.UUID, raw []byte, opts ImportOptions) (Imported, error)
	Export(ctx context.Context, userID, deckID uuid.UUID) (Export, error)
	Document(ctx context.Context, userID, deckID uuid.UUID) (Document, error)
	PlanDocument(ctx context.Context, userID, deckID uuid.UUID, raw []byte, version string) (Plan, error)
	ApplyDocument(ctx context.Context, userID, deckID uuid.UUID, raw []byte, version string) (Plan, Document, error)
	Split(ctx context.Context, userID, deckID uuid.UUID, size int) ([]Deck, error)
}
