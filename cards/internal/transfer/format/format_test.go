package format_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-cards/internal/transfer/format"
)

var limits = format.DefaultLimits()

func doc(cards ...format.Card) format.Document {
	return format.Document{Format: format.DocumentFormat, Version: format.DocumentVersion, Deck: format.Deck{Name: "Deck"}, Cards: cards}
}

func TestJSONRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	original := doc(format.Card{Question: "Q", Answer: "A"})
	require.NoError(t, format.WriteJSON(&buf, original))

	got, err := format.ParseJSON(buf.Bytes(), limits)

	require.NoError(t, err)
	require.Equal(t, original, got)
}

func TestParseJSONRejects(t *testing.T) {
	tests := []struct {
		name, raw, message string
	}{
		{"unknown field", `{"format":"mneme-deck","version":1,"deck":{"name":"x"},"cards":[],"script":"rm -rf /"}`, "unknown field"},
		{"trailing data", `{"format":"mneme-deck","version":1,"deck":{"name":"x"},"cards":[]} {}`, "single JSON document"},
		{"wrong format", `{"format":"anki","version":1,"deck":{"name":"x"},"cards":[]}`, `format must be "mneme-deck"`},
		{"future version", `{"format":"mneme-deck","version":2,"deck":{"name":"x"},"cards":[]}`, "version 2 is not supported"},
		{"wrong type", `{"format":"mneme-deck","version":"1","deck":{"name":"x"},"cards":[]}`, "wrong type"},
		{"syntax", `{"format":`, "not a valid mneme JSON deck"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := format.ParseJSON([]byte(tt.raw), limits)

			require.ErrorIs(t, err, format.ErrInvalid)
			require.ErrorContains(t, err, tt.message)
		})
	}
}

func TestValidate(t *testing.T) {
	long := strings.Repeat("я", format.MaxFieldRunes+1)
	file := uuid.NewV7()
	got, err := format.Validate(doc(
		format.Card{ID: "ignored", Question: "  Q ", Answer: " A "},
		format.Card{Question: "q", Answer: "a", Image: " " + file.String() + " "},
		format.Card{Question: "q", Answer: "a", Image: "https://upload.wikimedia.org/a.png"},
	), limits)
	require.NoError(t, err)
	require.Equal(t, "Q", got.Cards[0].Question)
	require.Equal(t, uuid.Nil(), got.Cards[0].ID)
	require.Equal(t, format.ImageRef{File: file}, got.Cards[1].Image)
	require.Equal(t, format.ImageRef{URL: "https://upload.wikimedia.org/a.png"}, got.Cards[2].Image)
	require.Equal(t, 1, got.Links())

	_, err = format.Validate(doc(
		format.Card{Question: "", Answer: "a"},
		format.Card{Question: "q", Answer: " "},
		format.Card{Question: long, Answer: "a"},
		format.Card{Question: "q\x00", Answer: "a"},
		format.Card{Question: "q", Answer: "a", Image: "images/x.jpg"},
		format.Card{Question: "q", Answer: "\xff"},
	), limits)
	require.ErrorIs(t, err, format.ErrInvalid)
	msg := err.Error()
	require.Contains(t, msg, "card 1: question is empty")
	require.Contains(t, msg, "card 2: answer is empty")
	require.Contains(t, msg, "card 3: question is longer than 5000 characters")
	require.Contains(t, msg, "card 4: not valid text")
	require.Contains(t, msg, "card 5: image must be a library file id or a public https link")
	require.Contains(t, msg, "and 1 more")

	_, err = format.Validate(doc(), limits)
	require.ErrorContains(t, err, "no cards")

	for _, raw := range []string{"http://example.com/a.png", "https://127.0.0.1/a.png", "https://localhost/a.png", "file:///etc/passwd"} {
		_, err = format.Validate(doc(format.Card{Question: "q", Answer: "a", Image: raw}), limits)
		require.ErrorContains(t, err, "public https link", raw)
	}
}

func TestValidateLimitsLinks(t *testing.T) {
	small := limits
	small.MaxLinks = 1
	_, err := format.Validate(doc(
		format.Card{Question: "q", Answer: "a", Image: "https://example.com/1.png"},
		format.Card{Question: "q", Answer: "a", Image: "https://example.com/1.png"},
		format.Card{Question: "q", Answer: "a", Image: "https://example.com/2.png"},
	), small)
	require.ErrorContains(t, err, "links 2 different images, at most 1")
}

func TestErrorShowsFirstProblems(t *testing.T) {
	err := &format.Error{Problems: []string{"a", "b", "c", "d", "e", "f", "g"}}

	require.Equal(t, "a; b; c; d; e; and 2 more", err.Error())
	require.Equal(t, "x", fmt.Sprint(&format.Error{Problems: []string{"x"}}))
}
