package domain_test

import (
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/cards/decks/domain"
)

var now = time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)

func TestNewDeck(t *testing.T) {
	longName := strings.Repeat("я", domain.MaxNameRunes)
	longDescription := strings.Repeat("x", domain.MaxDescriptionRunes)
	id := uuid.New()
	userID := uuid.New()
	tests := []struct {
		name            string
		id              uuid.UUID
		userID          uuid.UUID
		deckName        string
		description     string
		wantName        string
		wantDescription string
		wantMessage     string
	}{
		{name: "trims both fields", id: id, userID: userID, deckName: " Go ", description: "\tbasics\n", wantName: "Go", wantDescription: "basics"},
		{name: "empty description", id: id, userID: userID, deckName: "Go", description: "  ", wantName: "Go", wantDescription: ""},
		{name: "fields at limit", id: id, userID: userID, deckName: longName, description: longDescription, wantName: longName, wantDescription: longDescription},
		{name: "nil id", id: uuid.Nil(), userID: userID, deckName: "Go", wantMessage: "id is required"},
		{name: "nil user id", id: id, userID: uuid.Nil(), deckName: "Go", wantMessage: "user id is required"},
		{name: "blank name", id: id, userID: userID, deckName: " ", wantMessage: "name is required"},
		{name: "name over limit", id: id, userID: userID, deckName: longName + "я", wantMessage: "name is too long"},
		{name: "description over limit", id: id, userID: userID, deckName: "Go", description: longDescription + "x", wantMessage: "description is too long"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deck, err := domain.NewDeck(tt.id, tt.userID, tt.deckName, tt.description, now)

			if tt.wantMessage != "" {
				require.ErrorIs(t, err, domain.ErrInvalid)

				var validation *domain.ValidationError
				require.ErrorAs(t, err, &validation)
				require.Equal(t, tt.wantMessage, validation.Message)
				require.Equal(t, domain.Deck{}, deck)

				return
			}

			require.NoError(t, err)
			require.Equal(t, domain.Deck{
				ID:          tt.id,
				UserID:      tt.userID,
				Name:        tt.wantName,
				Description: tt.wantDescription,
				Visibility:  domain.Private,
				CreatedAt:   now,
				UpdatedAt:   now,
			}, deck)
		})
	}
}

func TestDeckEdit(t *testing.T) {
	deck, err := domain.NewDeck(uuid.New(), uuid.New(), "Go", "basics", now)
	require.NoError(t, err)
	later := now.Add(time.Hour)

	require.NoError(t, deck.Edit(" Rust ", "", later))

	require.Equal(t, "Rust", deck.Name)
	require.Empty(t, deck.Description)
	require.Equal(t, now, deck.CreatedAt)
	require.Equal(t, later, deck.UpdatedAt)
}

func TestDeckEditInvalidKeepsDeck(t *testing.T) {
	deck, err := domain.NewDeck(uuid.New(), uuid.New(), "Go", "basics", now)
	require.NoError(t, err)
	before := deck

	err = deck.Edit("", "x", now.Add(time.Hour))

	require.ErrorIs(t, err, domain.ErrInvalid)
	require.Equal(t, before, deck)
}
