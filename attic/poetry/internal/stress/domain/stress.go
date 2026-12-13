package domain

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/aretedu/mneme-poetry/internal/verse"
)

var (
	ErrInvalid    = errors.New("invalid request")
	ErrLoading    = errors.New("the stress dictionary is being loaded by another instance")
	ErrNoDatabase = errors.New("the stress dictionary is not loaded")
)

const (
	MaxWordRunes   = 60
	MaxLookupWords = 500
)

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

func (e *ValidationError) Is(target error) bool {
	return target == ErrInvalid
}

type Entry struct {
	Word    string
	Variant string
}

type Dictionary struct {
	Digest   string
	Words    int
	LoadedAt time.Time
}

func ParseEntry(line string) (Entry, bool) {
	line = strings.TrimSpace(line)
	if line == "" || strings.ContainsAny(line, " \t") {
		return Entry{}, false
	}

	words := verse.Words(line)
	if len(words) != 1 || words[0].Text != line {
		return Entry{}, false
	}

	positions := verse.Stresses(line)
	if len(positions) == 0 {
		return Entry{}, false
	}

	word := verse.Fold(line)
	if n := len([]rune(word)); n > MaxWordRunes {
		return Entry{}, false
	}

	return Entry{Word: word, Variant: EncodeVariant(positions)}, true
}

func EncodeVariant(positions []int) string {
	parts := make([]string, 0, len(positions))
	for _, p := range positions {
		parts = append(parts, strconv.Itoa(p))
	}

	return strings.Join(parts, ",")
}

func DecodeVariants(raw string) [][]int {
	var out [][]int

	for _, v := range strings.Split(raw, ";") {
		var positions []int

		for _, p := range strings.Split(v, ",") {
			n, err := strconv.Atoi(strings.TrimSpace(p))
			if err != nil || n < 0 {
				positions = nil
				break
			}

			positions = append(positions, n)
		}

		if len(positions) > 0 && !slices.ContainsFunc(out, func(o []int) bool { return slices.Equal(o, positions) }) {
			out = append(out, positions)
		}
	}

	return out
}

type Status string

const (
	StatusAmbiguous Status = "ambiguous"
	StatusUnknown   Status = "unknown"
)

type Finding struct {
	Line    int
	Start   int
	End     int
	Word    string
	Options []string
	Status  Status
}

type Analysis struct {
	Text     string
	Findings []Finding
}

func Analyze(text string, variants map[string][][]int) Analysis {
	lines := strings.Split(text, "\n")

	var findings []Finding

	for li, line := range lines {
		words := verse.Words(line)
		if len(words) == 0 {
			continue
		}

		runes := []rune(line)

		var b strings.Builder
		at := 0
		shift := 0

		for _, w := range words {
			b.WriteString(string(runes[at:w.Start]))
			at = w.End

			out := w.Text
			if verse.NeedsStress(w.Text) {
				options := variants[verse.Fold(w.Text)]
				switch {
				case len(options) == 1:
					out = verse.WithStresses(w.Text, options[0])
				case len(options) > 1:
					forms := make([]string, 0, len(options))
					for _, o := range options {
						forms = append(forms, verse.WithStresses(w.Text, o))
					}

					findings = append(findings, Finding{
						Line: li, Start: w.Start + shift, End: w.End + shift,
						Word: w.Text, Options: forms, Status: StatusAmbiguous,
					})
				default:
					findings = append(findings, Finding{
						Line: li, Start: w.Start + shift, End: w.End + shift, Word: w.Text, Status: StatusUnknown,
					})
				}
			}

			shift += len([]rune(out)) - len([]rune(w.Text))
			b.WriteString(out)
		}

		b.WriteString(string(runes[at:]))
		lines[li] = b.String()
	}

	return Analysis{Text: strings.Join(lines, "\n"), Findings: findings}
}

func WordsToLookup(text string) []string {
	seen := map[string]bool{}

	var out []string

	for _, line := range strings.Split(text, "\n") {
		for _, w := range verse.Words(line) {
			if !verse.NeedsStress(w.Text) {
				continue
			}

			key := verse.Fold(w.Text)
			if !seen[key] && len([]rune(key)) <= MaxWordRunes {
				seen[key] = true
				out = append(out, key)
			}
		}
	}

	return out
}

func LookupKey(word string) string {
	words := verse.Words(strings.TrimSpace(word))
	if len(words) != 1 {
		return ""
	}

	key := verse.Fold(words[0].Text)
	if len([]rune(key)) > MaxWordRunes {
		return ""
	}

	return key
}
