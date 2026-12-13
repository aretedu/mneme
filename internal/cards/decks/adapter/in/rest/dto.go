package rest

import (
	"time"
	"uuid"

	"github.com/aretedu/mneme/internal/cards/decks/domain"
	"github.com/aretedu/mneme/internal/cards/decks/usecase"
)

type deckRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (r deckRequest) input() usecase.DeckInput {
	return usecase.DeckInput{Name: r.Name, Description: r.Description}
}

type deckResponse struct {
	ID          uuid.UUID       `json:"id"`
	UserID      uuid.UUID       `json:"userId"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Visibility  string          `json:"visibility"`
	ShareToken  string          `json:"shareToken,omitempty"`
	PublishedAt *time.Time      `json:"publishedAt"`
	Origin      *originResponse `json:"origin"`
	Copies      int             `json:"copies"`
	FolderID    *uuid.UUID      `json:"folderId"`
	AILocked    bool            `json:"aiLocked"`
	CreatedAt   time.Time       `json:"createdAt"`
	UpdatedAt   time.Time       `json:"updatedAt"`
}

type originResponse struct {
	DeckID   uuid.UUID `json:"deckId"`
	AuthorID uuid.UUID `json:"authorId"`
}

type aiLockRequest struct {
	Locked *bool `json:"locked"`
}

type visibilityRequest struct {
	Visibility string `json:"visibility"`
}

type listResponse struct {
	Decks []deckResponse `json:"decks"`
}

func toDeckResponse(deck domain.Deck) deckResponse {
	return deckResponse{
		ID:          deck.ID,
		UserID:      deck.UserID,
		Name:        deck.Name,
		Description: deck.Description,
		Visibility:  string(deck.Visibility),
		ShareToken:  deck.ShareToken,
		PublishedAt: deck.PublishedAt,
		Copies:      deck.Copies,
		FolderID:    deck.FolderID,
		AILocked:    deck.AILocked,
		CreatedAt:   deck.CreatedAt,
		UpdatedAt:   deck.UpdatedAt,
	}
}

func toDeckResponseWithOrigin(deck domain.Deck) deckResponse {
	out := toDeckResponse(deck)
	if deck.Origin != nil {
		out.Origin = &originResponse{DeckID: deck.Origin.DeckID, AuthorID: deck.Origin.AuthorID}
	}

	return out
}

func toListResponse(decks []domain.Deck) listResponse {
	out := make([]deckResponse, 0, len(decks))
	for _, deck := range decks {
		out = append(out, toDeckResponseWithOrigin(deck))
	}

	return listResponse{Decks: out}
}

type folderRequest struct {
	Name     string     `json:"name"`
	ParentID *uuid.UUID `json:"parentId"`
}

type moveRequest struct {
	FolderID *uuid.UUID `json:"folderId"`
}

type folderResponse struct {
	ID        uuid.UUID  `json:"id"`
	ParentID  *uuid.UUID `json:"parentId"`
	Name      string     `json:"name"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
}

func toFolderResponse(f domain.Folder) folderResponse {
	return folderResponse{ID: f.ID, ParentID: f.ParentID, Name: f.Name, CreatedAt: f.CreatedAt, UpdatedAt: f.UpdatedAt}
}
