package verse

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"unicode"
	"unicode/utf8"
)

const Acute = '\u0301'

type Word struct {
	Text  string
	Start int
	End   int
}

type Line struct {
	Index int
	Text  string
}

type Stanza struct {
	Index int
	Lines []Line
	Key   string
}

type Poem struct {
	Stanzas []Stanza
	Lines   []Line
}

var precomposed = map[rune]string{
	'á': "a\u0301", 'é': "e\u0301", 'í': "i\u0301", 'ó': "o\u0301", 'ú': "u\u0301", 'ý': "y\u0301",
	'Á': "A\u0301", 'É': "E\u0301", 'Í': "I\u0301", 'Ó': "O\u0301", 'Ú': "U\u0301", 'Ý': "Y\u0301",
}

func Normalize(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	var out []string
	blank := false

	for _, raw := range strings.Split(text, "\n") {
		line := normalizeLine(raw)
		if line == "" {
			blank = len(out) > 0
			continue
		}

		if blank {
			out = append(out, "")
			blank = false
		}

		out = append(out, line)
	}

	return strings.Join(out, "\n")
}

func normalizeLine(raw string) string {
	runes := []rune(raw)

	var b strings.Builder
	space := false

	for i := 0; i < len(runes); i++ {
		r := runes[i]
		switch {
		case r == '+' && i+1 < len(runes) && IsVowel(runes[i+1]):
			if space && b.Len() > 0 {
				b.WriteByte(' ')
			}

			space = false
			b.WriteRune(runes[i+1])
			b.WriteRune(Acute)

			i++
			if i+1 < len(runes) && runes[i+1] == Acute {
				i++
			}

			continue
		case r == Acute:
			if last, _ := utf8.DecodeLastRuneInString(b.String()); IsVowel(last) {
				b.WriteRune(Acute)
			}

			continue
		case r == '\u0306' || r == '\u0308':
			if fixed, ok := combine(b.String(), r); ok {
				b.Reset()
				b.WriteString(fixed)
			}

			continue
		case unicode.IsSpace(r) || r == '\u00a0':
			space = true
			continue
		case unicode.IsControl(r) || r == '\ufeff' || r == '\u200b':
			continue
		}

		if space && b.Len() > 0 {
			b.WriteByte(' ')
		}

		space = false

		if s, ok := precomposed[r]; ok {
			b.WriteString(s)
			continue
		}

		b.WriteRune(r)
	}

	return b.String()
}

func combine(s string, mark rune) (string, bool) {
	last, size := utf8.DecodeLastRuneInString(s)

	pairs := map[[2]rune]rune{
		{'и', '\u0306'}: 'й', {'И', '\u0306'}: 'Й',
		{'і', '\u0308'}: 'ї', {'І', '\u0308'}: 'Ї',
		{'е', '\u0308'}: 'ё', {'Е', '\u0308'}: 'Ё',
	}
	if r, ok := pairs[[2]rune{last, mark}]; ok {
		return s[:len(s)-size] + string(r), true
	}

	return s, false
}

func Parse(text string) Poem {
	var (
		poem    Poem
		current []Line
	)
	flush := func() {
		if len(current) == 0 {
			return
		}

		poem.Stanzas = append(poem.Stanzas, Stanza{Index: len(poem.Stanzas), Lines: current, Key: StanzaKey(current)})
		current = nil
	}

	for _, raw := range strings.Split(Normalize(text), "\n") {
		if raw == "" {
			flush()
			continue
		}

		line := Line{Index: len(poem.Lines), Text: raw}
		poem.Lines = append(poem.Lines, line)
		current = append(current, line)
	}

	flush()

	return poem
}

func IsVowel(r rune) bool {
	return strings.ContainsRune("аеєиіїоуюяёыэАЕЄИІЇОУЮЯЁЫЭaeiouyAEIOUY", r)
}

func isApostrophe(r rune) bool {
	return r == '\'' || r == '’' || r == 'ʼ' || r == '`' || r == '‘'
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == Acute
}

func Words(line string) []Word {
	runes := []rune(line)

	var words []Word

	for i := 0; i < len(runes); {
		if !isWordRune(runes[i]) || runes[i] == Acute {
			i++
			continue
		}

		start := i
		for i < len(runes) {
			r := runes[i]
			if isWordRune(r) {
				i++
				continue
			}

			if (isApostrophe(r) || r == '-') && i+1 < len(runes) && isWordRune(runes[i+1]) && runes[i+1] != Acute {
				i++
				continue
			}

			break
		}

		words = append(words, Word{Text: string(runes[start:i]), Start: start, End: i})
	}

	return words
}

func Plain(word string) string {
	return strings.Map(func(r rune) rune {
		if r == Acute {
			return -1
		}

		if isApostrophe(r) {
			return '\''
		}

		return r
	}, word)
}

func Fold(word string) string {
	return strings.ToLower(Plain(word))
}

func Key(line string) string {
	words := Words(line)

	parts := make([]string, 0, len(words))
	for _, w := range words {
		parts = append(parts, Fold(w.Text))
	}

	return strings.Join(parts, " ")
}

func StanzaKey(lines []Line) string {
	keys := make([]string, 0, len(lines))
	for _, l := range lines {
		keys = append(keys, Key(l.Text))
	}

	sum := sha256.Sum256([]byte(strings.Join(keys, "\n")))

	return hex.EncodeToString(sum[:16])
}

func Vowels(word string) []int {
	var out []int

	for i, r := range []rune(Plain(word)) {
		if IsVowel(r) {
			out = append(out, i)
		}
	}

	return out
}

func Stresses(word string) []int {
	var out []int
	n := 0

	for _, r := range word {
		if r == Acute {
			out = append(out, n-1)
			continue
		}

		n++
	}

	return out
}

func WithStresses(plain string, positions []int) string {
	marks := make(map[int]bool, len(positions))
	for _, p := range positions {
		marks[p] = true
	}

	var b strings.Builder
	for i, r := range []rune(plain) {
		b.WriteRune(r)

		if marks[i] && IsVowel(r) {
			b.WriteRune(Acute)
		}
	}

	return b.String()
}

func NeedsStress(word string) bool {
	return len(Stresses(word)) == 0 && len(Vowels(word)) > 1
}
