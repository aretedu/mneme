package format_test

import (
	"strings"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/cards/transfer/format"
)

func editDoc(cards ...format.Card) format.Document {
	return format.Document{Format: format.DocumentFormat, Version: format.DocumentVersion, Deck: format.Deck{Name: " Deck ", Description: "d"}, Cards: cards}
}

func TestValidateEdit(t *testing.T) {
	id, image := uuid.NewV7(), uuid.NewV7()

	edit, err := format.ValidateEdit(editDoc(
		format.Card{ID: id.String(), Question: " Q ", Answer: "A", Image: image.String()},
		format.Card{Question: "new", Answer: "card"},
		format.Card{Question: "linked", Answer: "photo", Image: "https://example.com/a.webp"},
	), format.DefaultLimits())

	require.NoError(t, err)
	require.Equal(t, format.Edit{Name: "Deck", Description: "d", Cards: []format.EditCard{
		{ID: id, Question: "Q", Answer: "A", Image: format.ImageRef{File: image}},
		{Question: "new", Answer: "card"},
		{Question: "linked", Answer: "photo", Image: format.ImageRef{URL: "https://example.com/a.webp"}},
	}}, edit)
}

func TestValidateEditAllowsEmptyDeck(t *testing.T) {
	edit, err := format.ValidateEdit(editDoc(), format.DefaultLimits())

	require.NoError(t, err)
	require.Empty(t, edit.Cards)
}

func TestValidateEditRejects(t *testing.T) {
	id := uuid.NewV7()

	tests := map[string]struct {
		doc  format.Document
		want string
	}{
		"empty name":    {format.Document{Deck: format.Deck{Name: " "}}, "deck name is empty"},
		"bad id":        {editDoc(format.Card{ID: "nope", Question: "q", Answer: "a"}), `card 1: id "nope" is not valid`},
		"duplicate id":  {editDoc(format.Card{ID: id.String(), Question: "q", Answer: "a"}, format.Card{ID: id.String(), Question: "q", Answer: "a"}), "card 2: id is already used by card 1"},
		"bad image":     {editDoc(format.Card{ID: id.String(), Question: "q", Answer: "a", Image: "images/1.jpg"}), "card 1: image must be a library file id"},
		"private link":  {editDoc(format.Card{Question: "q", Answer: "a", Image: "https://10.0.0.1/a.png"}), "card 1: image must be"},
		"empty answer":  {editDoc(format.Card{Question: "q", Answer: " "}), "card 1: answer is empty"},
		"nul":           {editDoc(format.Card{Question: "q\x00", Answer: "a"}), "card 1: not valid text"},
		"long question": {editDoc(format.Card{Question: strings.Repeat("x", format.MaxFieldRunes+1), Answer: "a"}), "card 1: question is longer"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := format.ValidateEdit(tc.doc, format.DefaultLimits())

			require.ErrorIs(t, err, format.ErrInvalid)
			require.ErrorContains(t, err, tc.want)
		})
	}
}

func TestValidateEditCardLimit(t *testing.T) {
	limits := format.DefaultLimits()
	limits.MaxCards = 1

	_, err := format.ValidateEdit(editDoc(format.Card{Question: "q", Answer: "a"}, format.Card{Question: "q", Answer: "a"}), limits)

	require.ErrorContains(t, err, "more than 1 cards")
}
