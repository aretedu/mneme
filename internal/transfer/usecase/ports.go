package usecase

import (
	"context"
	"errors"
	"io"
	"uuid"

	"github.com/aretedu/mneme-cards/internal/content"
)

var (
	ErrNotFound    = errors.New("deck not found")
	ErrUnsupported = errors.New("format must be one of csv, tsv, json, yaml, zip")
	ErrBusy        = errors.New("too many imports right now, try again in a moment")
	ErrStale       = errors.New("the deck changed since you opened it; reload it and apply your edits again")
	ErrNoVersion   = errors.New("If-Match with the document version is required")
	ErrStorageFull = errors.New("your library is full: delete files you no longer need to free up space")
)

type Format string

const (
	CSV  Format = "csv"
	TSV  Format = "tsv"
	JSON Format = "json"
	YAML Format = "yaml"
	ZIP  Format = "zip"
)

func ParseFormat(raw string) (Format, error) {
	switch f := Format(raw); f {
	case CSV, TSV, JSON, YAML, ZIP:
		return f, nil
	case "yml":
		return YAML, nil
	}
	return "", ErrUnsupported
}

type Deck struct {
	ID          uuid.UUID
	Name        string
	Description string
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

type Changes struct {
	Create     []NewCard
	Update     []CardEdit
	Delete     []uuid.UUID
	DropImages []uuid.UUID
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
	Unchanged          int
}

func (p Plan) Empty() bool {
	return !p.Renamed && !p.DescriptionChanged && p.Created == 0 && p.Updated == 0 && len(p.Deleted) == 0 && p.ImagesRemoved == 0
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
	DeckID *uuid.UUID
	Name   string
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
	Create(ctx context.Context, userID uuid.UUID, name, description string) (Deck, error)
	Delete(ctx context.Context, userID, deckID uuid.UUID) error
	Update(ctx context.Context, userID, deckID uuid.UUID, name, description string) (Deck, error)
}

type Cards interface {
	List(ctx context.Context, userID, deckID uuid.UUID) ([]Card, error)
	CreateMany(ctx context.Context, userID, deckID uuid.UUID, cards []NewCard) (int, error)
	OpenImage(ctx context.Context, userID, cardID uuid.UUID) (io.ReadCloser, error)
	Apply(ctx context.Context, userID, deckID uuid.UUID, changes Changes) error
}

type Images interface {
	Normalize(r io.Reader) (Picture, error)
}

type Transfer interface {
	Import(ctx context.Context, userID uuid.UUID, f Format, raw []byte, opts ImportOptions) (Imported, error)
	Export(ctx context.Context, userID, deckID uuid.UUID, f Format) (Export, error)
	Document(ctx context.Context, userID, deckID uuid.UUID) (Document, error)
	PlanDocument(ctx context.Context, userID, deckID uuid.UUID, raw []byte, version string) (Plan, error)
	ApplyDocument(ctx context.Context, userID, deckID uuid.UUID, raw []byte, version string) (Plan, Document, error)
}
