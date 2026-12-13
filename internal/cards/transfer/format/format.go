package format

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/aretedu/mneme/internal/cards/content"
)

const (
	DocumentFormat  = "mneme-deck"
	DocumentVersion = 1
	MaxFieldRunes   = 5000
	MaxNameRunes    = 200
	MaxDescRunes    = 5000
	maxProblems     = 5
)

var ErrInvalid = errors.New("invalid file")

type Limits struct {
	MaxCards      int
	MaxTextBytes  int64
	MaxImageBytes int64
	MaxLinks      int
}

func DefaultLimits() Limits {
	return Limits{
		MaxCards:      5000,
		MaxTextBytes:  2 << 20,
		MaxImageBytes: 10 << 20,
		MaxLinks:      100,
	}
}

type Card struct {
	ID       string            `json:"id,omitempty"`
	Question string            `json:"question,omitempty"`
	Answer   string            `json:"answer,omitempty"`
	Front    *content.Document `json:"front,omitempty"`
	Back     *content.Document `json:"back,omitempty"`
	Image    string            `json:"image,omitempty"`
}

type Deck struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type Document struct {
	Format  string `json:"format"`
	Version int    `json:"version"`
	Deck    Deck   `json:"deck"`
	Cards   []Card `json:"cards"`
}

type Error struct {
	Problems []string
}

func (e *Error) Error() string {
	shown := e.Problems
	if len(shown) > maxProblems {
		shown = shown[:maxProblems]
	}

	msg := strings.Join(shown, "; ")
	if extra := len(e.Problems) - len(shown); extra > 0 {
		msg += fmt.Sprintf("; and %d more", extra)
	}

	return msg
}

func (e *Error) Is(target error) bool {
	return target == ErrInvalid
}

func invalid(format string, args ...any) error {
	return &Error{Problems: []string{fmt.Sprintf(format, args...)}}
}

func cleanText(s string) (string, bool) {
	if !utf8.ValidString(s) || strings.ContainsRune(s, 0) {
		return "", false
	}

	return strings.TrimSpace(s), true
}

func sides(card Card) (string, string, string) {
	question, okQ := cleanText(card.Question)

	answer, okA := cleanText(card.Answer)
	switch {
	case !okQ || !okA:
		return "", "", "not valid text"
	case question == "" && card.Front == nil:
		return "", "", "question is empty"
	case answer == "" && card.Back == nil:
		return "", "", "answer is empty"
	case utf8.RuneCountInString(question) > MaxFieldRunes:
		return "", "", fmt.Sprintf("question is longer than %d characters", MaxFieldRunes)
	case utf8.RuneCountInString(answer) > MaxFieldRunes:
		return "", "", fmt.Sprintf("answer is longer than %d characters", MaxFieldRunes)
	}

	return question, answer, ""
}

func checkHeader(doc Document) error {
	if doc.Format != DocumentFormat {
		return invalid("format must be %q", DocumentFormat)
	}

	if doc.Version != DocumentVersion {
		return invalid("version %d is not supported, expected %d", doc.Version, DocumentVersion)
	}

	return nil
}
