package usecase

import (
	"context"
	"errors"
	"io"
	"uuid"
)

var (
	ErrNotFound    = errors.New("deck not found")
	ErrUnsupported = errors.New("format must be one of csv, tsv, json, yaml, zip")
	ErrBusy        = errors.New("too many imports right now, try again in a moment")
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
	ImageType string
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
}

type Cards interface {
	List(ctx context.Context, userID, deckID uuid.UUID) ([]Card, error)
	CreateMany(ctx context.Context, userID, deckID uuid.UUID, cards []NewCard) (int, error)
	OpenImage(ctx context.Context, userID, cardID uuid.UUID) (io.ReadCloser, error)
}

type Images interface {
	Normalize(r io.Reader) (Picture, error)
}

type Transfer interface {
	Import(ctx context.Context, userID uuid.UUID, f Format, raw []byte, opts ImportOptions) (Imported, error)
	Export(ctx context.Context, userID, deckID uuid.UUID, f Format) (Export, error)
}
