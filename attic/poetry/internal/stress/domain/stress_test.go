package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseEntry(t *testing.T) {
	e, ok := ParseEntry("За\u0301мок\n")
	require.True(t, ok)
	require.Equal(t, Entry{Word: "замок", Variant: "1"}, e)

	e, ok = ParseEntry("А\u0301б'я-Палуа\u0301є")
	require.True(t, ok)
	require.Equal(t, Entry{Word: "аб'я-палуає", Variant: "0,9"}, e)

	_, ok = ParseEntry("а все\u0301 ж таки")
	require.False(t, ok)
	_, ok = ParseEntry("кіт")
	require.False(t, ok)
	_, ok = ParseEntry("")
	require.False(t, ok)
}

func TestDecodeVariants(t *testing.T) {
	require.Equal(t, [][]int{{1}, {3}}, DecodeVariants("1;3;1"))
	require.Equal(t, [][]int{{0, 9}}, DecodeVariants("0,9"))
	require.Empty(t, DecodeVariants("x"))
}

func TestAnalyzeAppliesUnambiguousAndReportsTheRest(t *testing.T) {
	text := "Старий замок, широкий Дніпр\nі кіт"
	variants := map[string][][]int{
		"старий":  {{4}},
		"замок":   {{1}, {3}},
		"широкий": {{3}},
	}
	got := Analyze(text, variants)
	require.Equal(t, "Стари\u0301й замок, широ\u0301кий Дніпр\nі кіт", got.Text)
	require.Len(t, got.Findings, 1)
	f := got.Findings[0]
	require.Equal(t, StatusAmbiguous, f.Status)
	require.Equal(t, []string{"за\u0301мок", "замо\u0301к"}, f.Options)
	require.Equal(t, "замок", string([]rune("Стари\u0301й замок")[f.Start:f.End]))
}

func TestAnalyzeKeepsManualStressAndReportsUnknown(t *testing.T) {
	got := Analyze("за\u0301мок ґаздиня", map[string][][]int{"замок": {{3}}})
	require.Equal(t, "за\u0301мок ґаздиня", got.Text)
	require.Len(t, got.Findings, 1)
	require.Equal(t, StatusUnknown, got.Findings[0].Status)
	require.Equal(t, 7, got.Findings[0].Start)
}

func TestWordsToLookup(t *testing.T) {
	require.Equal(t, []string{"замок", "п'ятеро"}, WordsToLookup("Замок і замок кіт\nП’ятеро за\u0301мок"))
}
