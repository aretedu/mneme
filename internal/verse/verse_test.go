package verse

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNormalizeCollapsesBlankLinesAndSpaces(t *testing.T) {
	in := "\r\n  Реве  та\tстогне\u00a0Дніпр широкий,  \r\n\r\n\r\n\nСердитий вітер завива\n\n"
	require.Equal(t, "Реве та стогне Дніпр широкий,\n\nСердитий вітер завива", Normalize(in))
}

func TestNormalizePlusMarksBecomeAcute(t *testing.T) {
	require.Equal(t, "за\u0301мок і замо\u0301к", Normalize("з+амок і зам+ок"))
	require.Equal(t, "C++ і за\u0301мок", Normalize("C++ і з+а\u0301мок"))
}

func TestNormalizeFixesDecomposedLetters(t *testing.T) {
	require.Equal(t, "й ї", Normalize("и\u0306 і\u0308"))
	require.Equal(t, "cafe\u0301", Normalize("café"))
}

func TestNormalizeDropsStrayAcute(t *testing.T) {
	require.Equal(t, "кіт", Normalize("к\u0301іт"))
}

func TestParseStanzasAndLines(t *testing.T) {
	p := Parse("Раз\nДва\n\nТри\n\n\nЧотири\nП'ять")
	require.Len(t, p.Stanzas, 3)
	require.Len(t, p.Lines, 5)
	require.Equal(t, []Line{{Index: 2, Text: "Три"}}, p.Stanzas[1].Lines)
	require.Equal(t, 4, p.Stanzas[2].Lines[1].Index)
	require.Equal(t, 2, p.Stanzas[2].Index)
}

func TestStanzaKeyIgnoresPunctuationCaseAndStress(t *testing.T) {
	a := Parse("Реве та стогне, Дніпр широкий!").Stanzas[0].Key
	b := Parse("реве\u0301 та сто\u0301гне Дніпр широ\u0301кий").Stanzas[0].Key
	c := Parse("реве та стогне Дніпро широкий").Stanzas[0].Key
	require.Equal(t, a, b)
	require.NotEqual(t, a, c)
}

func TestWords(t *testing.T) {
	words := Words("П’ять замо\u0301к-бли\u0301скавка — 12, yes!")

	texts := make([]string, 0, len(words))
	for _, w := range words {
		texts = append(texts, w.Text)
	}

	require.Equal(t, []string{"П’ять", "замо\u0301к-бли\u0301скавка", "12", "yes"}, texts)
	require.Equal(t, 0, words[0].Start)
	require.Equal(t, 5, words[0].End)
}

func TestStressHelpers(t *testing.T) {
	require.Equal(t, []int{3}, Stresses("замо\u0301к"))
	require.Equal(t, []int{1, 3}, Vowels("замо\u0301к"))
	require.Equal(t, "за\u0301мок", WithStresses("замок", []int{1}))
	require.Equal(t, "замок", WithStresses("замок", []int{2}))
	require.True(t, NeedsStress("замок"))
	require.False(t, NeedsStress("за\u0301мок"))
	require.False(t, NeedsStress("кіт"))
	require.Equal(t, "п'ять", Fold("П’ять"))
}
