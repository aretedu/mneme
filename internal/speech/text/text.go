package text

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	MaxPauseSeconds = 10.0
	acute           = '́'
)

type Piece struct {
	Text  string
	Pause float64
}

var pauseMarkup = regexp.MustCompile(`(?i)\[\s*(?:pause|пауза)\s+(\d+(?:[.,]\d+)?)\s*(ms|мс|s|с)?\s*\]`)

func Parse(input string) []Piece {
	var pieces []Piece

	last := 0
	for _, m := range pauseMarkup.FindAllStringSubmatchIndex(input, -1) {
		if chunk := strings.TrimSpace(input[last:m[0]]); chunk != "" {
			pieces = append(pieces, Piece{Text: chunk})
		}

		value, _ := strconv.ParseFloat(strings.ReplaceAll(input[m[2]:m[3]], ",", "."), 64)
		if m[4] >= 0 {
			if unit := strings.ToLower(input[m[4]:m[5]]); unit == "ms" || unit == "мс" {
				value /= 1000
			}
		}

		pieces = append(pieces, Piece{Pause: min(value, MaxPauseSeconds)})
		last = m[1]
	}

	if chunk := strings.TrimSpace(input[last:]); chunk != "" {
		pieces = append(pieces, Piece{Text: chunk})
	}

	return pieces
}

func DetectLanguage(s string) string {
	cyrillic, latin := 0, 0

	for _, r := range s {
		switch {
		case unicode.Is(unicode.Cyrillic, r):
			cyrillic++
		case unicode.Is(unicode.Latin, r):
			latin++
		}
	}

	if cyrillic > 0 && cyrillic >= latin {
		return "uk"
	}

	return "en"
}

func Sentences(s string) []string {
	var (
		out []string
		b   strings.Builder
	)
	flush := func() {
		if t := strings.TrimSpace(b.String()); t != "" && hasWord(t) {
			out = append(out, t)
		}

		b.Reset()
	}

	runes := []rune(s)
	for i, r := range runes {
		switch {
		case r == '\n' || r == '\r':
			if t := strings.TrimSpace(b.String()); t != "" && !strings.ContainsRune(".!?…", lastRune(t)) {
				b.WriteRune('.')
			}

			flush()
		case r == '.' || r == '!' || r == '?' || r == '…':
			b.WriteRune(r)

			next := rune(0)
			if i+1 < len(runes) {
				next = runes[i+1]
			}

			if r == '.' && unicode.IsDigit(next) {
				continue
			}

			if next == 0 || unicode.IsSpace(next) || next == '"' || next == '»' || next == ')' {
				flush()
			}
		default:
			b.WriteRune(r)
		}
	}

	flush()

	return out
}

type Clause struct {
	Text  string
	Punct string
}

func Clauses(sentence string) []Clause {
	var (
		out []Clause
		b   strings.Builder
	)

	for _, r := range sentence {
		if strings.ContainsRune(",;:.!?", r) {
			if t := strings.TrimSpace(b.String()); t != "" {
				out = append(out, Clause{Text: t, Punct: string(r)})
			} else if n := len(out); n > 0 && out[n-1].Punct == "" {
				out[n-1].Punct = string(r)
			}

			b.Reset()

			continue
		}

		if r == '…' {
			if t := strings.TrimSpace(b.String()); t != "" {
				out = append(out, Clause{Text: t, Punct: "."})
			}

			b.Reset()

			continue
		}

		b.WriteRune(r)
	}

	if t := strings.TrimSpace(b.String()); t != "" {
		out = append(out, Clause{Text: t})
	}

	return out
}

var number = regexp.MustCompile(`-?\d+(?:[.,]\d+)?`)

func NormalizeUkrainian(sentence string, allowed func(rune) bool) string {
	sentence = number.ReplaceAllStringFunc(sentence, ukrainianNumber)

	var b strings.Builder
	space := false
	stressNext := false

	for _, r := range strings.ToLower(sentence) {
		switch r {
		case '’', 'ʼ', '`', '‘', '´':
			r = '\''
		case '–', '―':
			r = '—'
		case '…':
			r = '.'
		case '«', '»', '"', '„', '“', '”', '(', ')', '[', ']', '{', '}', '*', '_':
			space = true
			continue
		case '+':
			stressNext = true
			continue
		}

		if unicode.IsSpace(r) {
			space = b.Len() > 0
			continue
		}

		if latin, ok := transliteration[r]; ok {
			if space {
				b.WriteByte(' ')
				space = false
			}

			b.WriteString(latin)

			continue
		}

		if !allowed(r) {
			continue
		}

		if space && !strings.ContainsRune(".,!?;:", r) {
			b.WriteByte(' ')
		}

		space = false
		b.WriteRune(r)

		if stressNext && isUkrainianVowel(r) && allowed(acute) {
			b.WriteRune(acute)
			stressNext = false
		}
	}

	return strings.TrimSpace(b.String())
}

func isUkrainianVowel(r rune) bool {
	return strings.ContainsRune("аеєиіїоуюя", r)
}

var transliteration = map[rune]string{
	'a': "а", 'b': "б", 'c': "к", 'd': "д", 'e': "е", 'f': "ф", 'g': "г", 'h': "х", 'i': "і",
	'j': "дж", 'k': "к", 'l': "л", 'm': "м", 'n': "н", 'o': "о", 'p': "п", 'q': "к", 'r': "р",
	's': "с", 't': "т", 'u': "у", 'v': "в", 'w': "в", 'x': "кс", 'y': "и", 'z': "з",
}

func hasWord(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return true
		}
	}

	return false
}

func lastRune(s string) rune {
	r, _ := utf8.DecodeLastRuneInString(s)
	return r
}

func ukrainianNumber(raw string) string {
	negative := strings.HasPrefix(raw, "-")
	raw = strings.TrimPrefix(raw, "-")
	whole, fraction, _ := strings.Cut(strings.ReplaceAll(raw, ",", "."), ".")

	words := integerWords(whole)
	if fraction != "" {
		words += " кома " + integerWords(fraction)
	}

	if negative {
		words = "мінус " + words
	}

	return " " + words + " "
}

func integerWords(digits string) string {
	digits = strings.TrimLeft(digits, "0")
	if digits == "" {
		return "нуль"
	}

	if len(digits) > 12 {
		var parts []string
		for _, d := range digits {
			parts = append(parts, units[d-'0'])
		}

		return strings.Join(parts, " ")
	}

	n, _ := strconv.ParseInt(digits, 10, 64)

	return CardinalUkrainian(n)
}

var (
	units        = []string{"нуль", "один", "два", "три", "чотири", "п'ять", "шість", "сім", "вісім", "дев'ять"}
	unitsFemale  = []string{"нуль", "одна", "дві", "три", "чотири", "п'ять", "шість", "сім", "вісім", "дев'ять"}
	teens        = []string{"десять", "одинадцять", "дванадцять", "тринадцять", "чотирнадцять", "п'ятнадцять", "шістнадцять", "сімнадцять", "вісімнадцять", "дев'ятнадцять"}
	tens         = []string{"", "", "двадцять", "тридцять", "сорок", "п'ятдесят", "шістдесят", "сімдесят", "вісімдесят", "дев'яносто"}
	hundreds     = []string{"", "сто", "двісті", "триста", "чотириста", "п'ятсот", "шістсот", "сімсот", "вісімсот", "дев'ятсот"}
	scaleForms   = [][3]string{{"мільярд", "мільярди", "мільярдів"}, {"мільйон", "мільйони", "мільйонів"}, {"тисяча", "тисячі", "тисяч"}}
	scaleValues  = []int64{1_000_000_000, 1_000_000, 1_000}
	scaleFemales = []bool{false, false, true}
)

func CardinalUkrainian(n int64) string {
	if n == 0 {
		return "нуль"
	}

	if n < 0 {
		return "мінус " + CardinalUkrainian(-n)
	}

	var parts []string

	for i, scale := range scaleValues {
		if group := n / scale; group > 0 {
			parts = append(parts, triple(group, scaleFemales[i]), plural(group, scaleForms[i]))
			n %= scale
		}
	}

	if n > 0 {
		parts = append(parts, triple(n, false))
	}

	return strings.Join(parts, " ")
}

func triple(n int64, female bool) string {
	if n >= 1000 {
		return CardinalUkrainian(n)
	}

	var parts []string
	if h := n / 100; h > 0 {
		parts = append(parts, hundreds[h])
	}

	rest := n % 100
	switch {
	case rest >= 20:
		parts = append(parts, tens[rest/10])
		if u := rest % 10; u > 0 {
			parts = append(parts, unit(u, female))
		}
	case rest >= 10:
		parts = append(parts, teens[rest-10])
	case rest > 0:
		parts = append(parts, unit(rest, female))
	}

	return strings.Join(parts, " ")
}

func unit(n int64, female bool) string {
	if female {
		return unitsFemale[n]
	}

	return units[n]
}

func plural(n int64, forms [3]string) string {
	switch {
	case n%100 >= 11 && n%100 <= 14:
		return forms[2]
	case n%10 == 1:
		return forms[0]
	case n%10 >= 2 && n%10 <= 4:
		return forms[1]
	}

	return forms[2]
}
