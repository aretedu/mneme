package text_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-audio/internal/speech/text"
)

var tokens = func() func(rune) bool {
	set := map[rune]bool{}
	for _, r := range " !',-.:;?абвгґдеєжзиіїйклмнопрстуфхцчшщьюя́—" {
		set[r] = true
	}

	return func(r rune) bool { return set[r] }
}()

func TestParsePauses(t *testing.T) {
	got := text.Parse("Привіт [pause 1.5] світе [пауза 300мс][PAUSE 99s]кінець")

	require.Equal(t, []text.Piece{
		{Text: "Привіт"},
		{Pause: 1.5},
		{Text: "світе"},
		{Pause: 0.3},
		{Pause: text.MaxPauseSeconds},
		{Text: "кінець"},
	}, got)
	require.Empty(t, text.Parse("  "))
}

func TestDetectLanguage(t *testing.T) {
	require.Equal(t, "uk", text.DetectLanguage("Привіт, як справи?"))
	require.Equal(t, "en", text.DetectLanguage("Hello there"))
	require.Equal(t, "uk", text.DetectLanguage("слово word"))
	require.Equal(t, "en", text.DetectLanguage("123"))
}

func TestSentences(t *testing.T) {
	require.Equal(t,
		[]string{"Перше речення.", "Друге!", "Число 3.5 тут?", "Рядок без крапки.", "Кінець…"},
		text.Sentences("Перше речення. Друге! Число 3.5 тут?\nРядок без крапки\nКінець…"))
	require.Empty(t, text.Sentences(" ... !!! "))
}

func TestClauses(t *testing.T) {
	require.Equal(t,
		[]text.Clause{{Text: "Hello", Punct: ","}, {Text: "world", Punct: "!"}},
		text.Clauses("Hello, world!"))
	require.Equal(t, []text.Clause{{Text: "a", Punct: "."}, {Text: "b"}}, text.Clauses("a… b"))
}

func TestNormalizeUkrainian(t *testing.T) {
	tests := map[string]string{
		"Привіт, Світе!":       "привіт, світе!",
		"м’ята і пам`ять":      "м'ята і пам'ять",
		"з+амок і зам+ок":      "за́мок і замо́к",
		"«Лапки» (дужки)":      "лапки дужки",
		"шукати (у словнику).": "шукати у словнику.",
		"У 2024 році":          "у дві тисячі двадцять чотири році",
		"-5 градусів":          "мінус п'ять градусів",
		"Пі = 3,14":            "пі три кома чотирнадцять",
		"Mneme":                "мнеме",
		"Тире – тут…":          "тире — тут.",
		"емодзі 🙂 зникає":      "емодзі зникає",
	}
	for in, want := range tests {
		t.Run(in, func(t *testing.T) {
			require.Equal(t, want, text.NormalizeUkrainian(in, tokens))
		})
	}
}

func TestCardinalUkrainian(t *testing.T) {
	tests := map[int64]string{
		0:             "нуль",
		1:             "один",
		11:            "одинадцять",
		21:            "двадцять один",
		100:           "сто",
		215:           "двісті п'ятнадцять",
		1000:          "одна тисяча",
		2000:          "дві тисячі",
		5000:          "п'ять тисяч",
		11000:         "одинадцять тисяч",
		21000:         "двадцять одна тисяча",
		1_000_000:     "один мільйон",
		3_400_000:     "три мільйони чотириста тисяч",
		2_000_000_001: "два мільярди один",
		-42:           "мінус сорок два",
	}
	for n, want := range tests {
		require.Equal(t, want, text.CardinalUkrainian(n), n)
	}
}

func TestLongDigitStringsAreReadDigitByDigit(t *testing.T) {
	got := text.NormalizeUkrainian("1234567890123", tokens)
	require.True(t, strings.HasPrefix(got, "один два три"), got)
}
