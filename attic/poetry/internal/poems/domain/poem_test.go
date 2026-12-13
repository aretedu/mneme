package domain

import (
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"
)

var now = time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)

func TestNewDerivesFieldsAndDefaults(t *testing.T) {
	p, err := New(uuid.NewV7(), uuid.NewV7(), nil, Input{Text: "  Реве та стогне Дніпр широкий,\nСердитий вітер завива\n\n\nДодолу верби гне високі"}, now)
	require.NoError(t, err)
	require.Equal(t, "Реве та стогне Дніпр широкий", p.Title)
	require.Equal(t, AuthorshipOther, p.Authorship)
	require.Equal(t, "uk", p.Language)
	require.Equal(t, 2, p.Stanzas)
	require.Equal(t, 3, p.Lines)
	require.Equal(t, "Реве та стогне Дніпр широкий,\nСердитий вітер завива\n\nДодолу верби гне високі", p.Text)

	dots, err := New(uuid.NewV7(), uuid.NewV7(), nil, Input{Text: "…"}, now)
	require.NoError(t, err)
	require.Equal(t, "***", dots.Title)

	en, err := New(uuid.NewV7(), uuid.NewV7(), nil, Input{Text: "Because I could not stop for Death"}, now)
	require.NoError(t, err)
	require.Equal(t, "en", en.Language)
}

func TestEditValidation(t *testing.T) {
	cases := map[string]Input{
		"empty":      {Text: " \n\n "},
		"authorship": {Text: "x", Authorship: "stolen"},
		"language":   {Text: "x", Language: "de"},
		"voice":      {Text: "x", Voice: "bad voice"},
		"line":       {Text: strings.Repeat("а", MaxLineRunes+1)},
		"title":      {Text: "x", Title: strings.Repeat("т", MaxTitleRunes+1)},
		"lines":      {Text: strings.Repeat("рядок\n", MaxLines+1)},
	}
	for name, in := range cases {
		_, err := New(uuid.NewV7(), uuid.NewV7(), nil, in, now)
		require.ErrorIs(t, err, ErrInvalid, name)
	}

	_, err := New(uuid.NewV7(), uuid.NewV7(), nil, Input{Text: "x", Voice: "character:" + uuid.NewV7().String(), Authorship: "own"}, now)
	require.NoError(t, err)
	_, err = New(uuid.NewV7(), uuid.NewV7(), nil, Input{Text: "x", Voice: "voice:uk-lada"}, now)
	require.NoError(t, err)
}
