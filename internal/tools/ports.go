package tools

import (
	"context"
	"errors"
	"uuid"
)

type Deck struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Cards       int    `json:"cards"`
	Folder      string `json:"folder,omitempty"`
	Locked      bool   `json:"locked_against_ai"`
	Visibility  string `json:"visibility"`
	UpdatedAt   string `json:"updated_at"`
}

type Document struct {
	DeckID  string
	JSON    string
	Version string
	Locked  bool
}

type Imported struct {
	DeckID  string
	Cards   int
	Created bool
}

type DeletedCard struct {
	ID       string `json:"id"`
	Question string `json:"question"`
}

type Plan struct {
	Renamed            bool          `json:"renamed"`
	DescriptionChanged bool          `json:"description_changed"`
	Created            int           `json:"created"`
	Updated            int           `json:"updated"`
	Deleted            []DeletedCard `json:"deleted"`
	ImagesRemoved      int           `json:"images_removed"`
	ImagesAdded        int           `json:"images_added"`
	Unchanged          int           `json:"unchanged"`
}

type Cards interface {
	ListDecks(ctx context.Context, userID uuid.UUID) ([]Deck, error)
	GetDocument(ctx context.Context, userID uuid.UUID, deckID string) (Document, error)
	Import(ctx context.Context, userID uuid.UUID, json, deckID, name string) (Imported, error)
	Apply(ctx context.Context, userID uuid.UUID, deckID, json, version string, dryRun bool) (Plan, Document, error)
	DeleteDeck(ctx context.Context, userID uuid.UUID, deckID string) (int, error)
}

type Refusal struct {
	Message string
	Stale   bool
}

func (e *Refusal) Error() string {
	return e.Message
}

var ErrReadOnly = errors.New("this connection can only read decks; reconnect mneme with write access to change them")
