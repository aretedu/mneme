package text_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-audio/internal/speech/text"
)

func TestSegmentsSplitByScript(t *testing.T) {
	tests := map[string][]text.Segment{
		"apple — яблуко.": {
			{Language: "en", Text: "apple —"},
			{Language: "uk", Text: "яблуко."},
		},
		"Слово «thorough» означає ретельний.": {
			{Language: "uk", Text: "Слово"},
			{Language: "en", Text: "«thorough»"},
			{Language: "uk", Text: "означає ретельний."},
		},
		"five apples — 5 яблук": {
			{Language: "en", Text: "five apples —"},
			{Language: "uk", Text: "5 яблук"},
		},
		"to be, бути": {
			{Language: "en", Text: "to be,"},
			{Language: "uk", Text: "бути"},
		},
		"м'ята і пам'ять": {
			{Language: "uk", Text: "м'ята і пам'ять"},
		},
		"don't (не роби)": {
			{Language: "en", Text: "don't"},
			{Language: "uk", Text: "(не роби)"},
		},
		"з+амок, castle": {
			{Language: "uk", Text: "з+амок,"},
			{Language: "en", Text: "castle"},
		},
		"42": {
			{Language: "", Text: "42"},
		},
	}
	for input, want := range tests {
		require.Equal(t, want, text.Segments(input), input)
	}

	require.Empty(t, text.Segments(" — "))
}

func TestSpeakableEndsWithPunctuation(t *testing.T) {
	tests := []struct {
		segment text.Segment
		last    bool
		want    string
	}{
		{text.Segment{Text: "apple —"}, false, "apple."},
		{text.Segment{Text: "apple —"}, true, "apple."},
		{text.Segment{Text: "thorough"}, true, "thorough."},
		{text.Segment{Text: "to be,"}, false, "to be,"},
		{text.Segment{Text: "to be,"}, true, "to be."},
		{text.Segment{Text: "Що це?"}, true, "Що це?"},
		{text.Segment{Text: "Ну…"}, false, "Ну…"},
		{text.Segment{Text: " — "}, true, ""},
	}
	for _, tt := range tests {
		require.Equal(t, tt.want, tt.segment.Speakable(tt.last), tt.segment.Text)
	}
}
