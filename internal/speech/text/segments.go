package text

import (
	"strings"
	"unicode"
)

type Segment struct {
	Language string
	Text     string
}

func ScriptLanguage(r rune) string {
	switch {
	case unicode.Is(unicode.Cyrillic, r):
		return "uk"
	case unicode.Is(unicode.Latin, r):
		return "en"
	}

	return ""
}

func Segments(sentence string) []Segment {
	var (
		out     []Segment
		run     strings.Builder
		pending []rune
	)
	language := ""

	for _, r := range sentence {
		l := ScriptLanguage(r)
		if l == "" {
			pending = append(pending, r)
			continue
		}

		if language != "" && l != language {
			cut := attachedToNext(pending)
			run.WriteString(string(pending[:cut]))

			if t := strings.TrimSpace(run.String()); t != "" {
				out = append(out, Segment{Language: language, Text: t})
			}

			run.Reset()
			pending = pending[cut:]
		}

		language = l
		run.WriteString(string(pending))
		pending = pending[:0]
		run.WriteRune(r)
	}

	run.WriteString(string(pending))

	if t := strings.TrimSpace(run.String()); t != "" && hasWord(t) {
		out = append(out, Segment{Language: language, Text: t})
	}

	return out
}

func attachedToNext(pending []rune) int {
	cut := len(pending)
	for cut > 0 && opensWord(pending[cut-1]) {
		cut--
	}

	for {
		j := cut
		for j > 0 && unicode.IsSpace(pending[j-1]) {
			j--
		}

		if j == 0 || !unicode.IsDigit(pending[j-1]) {
			return cut
		}

		for j > 0 && opensWord(pending[j-1]) {
			j--
		}

		cut = j
	}
}

func opensWord(r rune) bool {
	return unicode.IsDigit(r) || strings.ContainsRune(`([{«„“"'+-`, r)
}

const (
	continuing = ",;:"
	ending     = ".!?…"
)

func (s Segment) Speakable(last bool) string {
	t := strings.TrimRightFunc(s.Text, func(r rune) bool {
		return unicode.IsSpace(r) || strings.ContainsRune("—–-―", r)
	})
	if t == "" {
		return ""
	}

	end := lastRune(t)
	switch {
	case strings.ContainsRune(ending, end):
		return t
	case strings.ContainsRune(continuing, end) && !last:
		return t
	case strings.ContainsRune(continuing, end):
		return t[:len(t)-len(string(end))] + "."
	}

	return t + "."
}
