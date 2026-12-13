package domain_test

import (
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/cards/cards/domain"
	"github.com/aretedu/mneme/internal/cards/content"
)

var now = time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)

func TestNewCard(t *testing.T) {
	long := strings.Repeat("x", domain.MaxFieldRunes)
	id := uuid.New()
	userID := uuid.New()
	deckID := uuid.New()
	tests := []struct {
		name        string
		id          uuid.UUID
		userID      uuid.UUID
		deckID      uuid.UUID
		title       string
		content     string
		wantTitle   string
		wantContent string
		wantMessage string
	}{
		{name: "trims both fields", id: id, userID: userID, deckID: deckID, title: " a ", content: "\tb\n", wantTitle: "a", wantContent: "b"},
		{name: "title at limit", id: id, userID: userID, deckID: deckID, title: long, content: "b", wantTitle: long, wantContent: "b"},
		{name: "multibyte title at limit", id: id, userID: userID, deckID: deckID, title: strings.Repeat("я", domain.MaxFieldRunes), content: "b", wantTitle: strings.Repeat("я", domain.MaxFieldRunes), wantContent: "b"},
		{name: "nil id", id: uuid.Nil(), userID: userID, deckID: deckID, title: "a", content: "b", wantMessage: "id is required"},
		{name: "nil user id", id: id, userID: uuid.Nil(), deckID: deckID, title: "a", content: "b", wantMessage: "user id is required"},
		{name: "nil deck id", id: id, userID: userID, deckID: uuid.Nil(), title: "a", content: "b", wantMessage: "deck id is required"},
		{name: "empty title", id: id, userID: userID, deckID: deckID, title: "", content: "b", wantMessage: "title is required"},
		{name: "blank content", id: id, userID: userID, deckID: deckID, title: "a", content: " ", wantMessage: "content is required"},
		{name: "title over limit", id: id, userID: userID, deckID: deckID, title: long + "x", content: "b", wantMessage: "title is too long"},
		{name: "content over limit", id: id, userID: userID, deckID: deckID, title: "a", content: long + "x", wantMessage: "content is too long"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			card, err := domain.NewCard(tt.id, tt.userID, tt.deckID, tt.title, tt.content, now)

			if tt.wantMessage != "" {
				require.ErrorIs(t, err, domain.ErrInvalid)

				var validation *domain.ValidationError
				require.ErrorAs(t, err, &validation)
				require.Equal(t, tt.wantMessage, validation.Message)
				require.Equal(t, domain.Card{}, card)

				return
			}

			require.NoError(t, err)
			require.Equal(t, domain.Card{
				ID:        tt.id,
				UserID:    tt.userID,
				DeckID:    tt.deckID,
				Title:     tt.wantTitle,
				Content:   tt.wantContent,
				Front:     content.FromText(tt.wantTitle),
				Back:      content.FromText(tt.wantContent),
				CreatedAt: now,
				UpdatedAt: now,
			}, card)
		})
	}
}

func TestCardEdit(t *testing.T) {
	card, err := domain.NewCard(uuid.New(), uuid.New(), uuid.New(), "title", "content", now)
	require.NoError(t, err)
	later := now.Add(time.Hour)

	movedTo := uuid.New()

	require.NoError(t, card.Edit(movedTo, "  new title ", "new content", later))

	require.Equal(t, movedTo, card.DeckID)
	require.Equal(t, "new title", card.Title)
	require.Equal(t, "new content", card.Content)
	require.Equal(t, now, card.CreatedAt)
	require.Equal(t, later, card.UpdatedAt)
}

func TestCardEditInvalidKeepsCard(t *testing.T) {
	card, err := domain.NewCard(uuid.New(), uuid.New(), uuid.New(), "title", "content", now)
	require.NoError(t, err)
	before := card

	for _, edit := range []func() error{
		func() error { return card.Edit(card.DeckID, "", "x", now.Add(time.Hour)) },
		func() error { return card.Edit(uuid.Nil(), "a", "x", now.Add(time.Hour)) },
	} {
		require.ErrorIs(t, edit(), domain.ErrInvalid)
		require.Equal(t, before, card)
	}
}
