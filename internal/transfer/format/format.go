package format

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/aretedu/mneme-cards/internal/content"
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
	MaxCards            int
	MaxTextBytes        int64
	MaxArchiveBytes     int64
	MaxImageBytes       int64
	MaxArchiveExtracted int64
	MaxCompressionRatio int64
	MaxImagesPerArchive int
	MaxYAMLDepth        int
	MaxYAMLNodes        int
}

func DefaultLimits() Limits {
	return Limits{
		MaxCards:            5000,
		MaxTextBytes:        2 << 20,
		MaxArchiveBytes:     50 << 20,
		MaxImageBytes:       10 << 20,
		MaxArchiveExtracted: 200 << 20,
		MaxCompressionRatio: 100,
		MaxImagesPerArchive: 5000,
		MaxYAMLDepth:        8,
		MaxYAMLNodes:        100_000,
	}
}

type Card struct {
	ID       string            `json:"id,omitempty" yaml:"id,omitempty"`
	Question string            `json:"question,omitempty" yaml:"question,omitempty"`
	Answer   string            `json:"answer,omitempty" yaml:"answer,omitempty"`
	Front    *content.Document `json:"front,omitempty" yaml:"front,omitempty"`
	Back     *content.Document `json:"back,omitempty" yaml:"back,omitempty"`
	Image    string            `json:"image,omitempty" yaml:"image,omitempty"`
}

type Deck struct {
	Name        string `json:"name" yaml:"name"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
}

type Document struct {
	Format  string `json:"format" yaml:"format"`
	Version int    `json:"version" yaml:"version"`
	Deck    Deck   `json:"deck" yaml:"deck"`
	Cards   []Card `json:"cards" yaml:"cards"`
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

func Validate(doc Document, limits Limits, allowImages bool) (Document, error) {
	var problems []string
	add := func(format string, args ...any) {
		problems = append(problems, fmt.Sprintf(format, args...))
	}

	name, ok := cleanText(doc.Deck.Name)
	if !ok {
		add("deck name is not valid text")
	} else if utf8.RuneCountInString(name) > MaxNameRunes {
		add("deck name is longer than %d characters", MaxNameRunes)
	}
	description, ok := cleanText(doc.Deck.Description)
	if !ok {
		add("deck description is not valid text")
	} else if utf8.RuneCountInString(description) > MaxDescRunes {
		add("deck description is longer than %d characters", MaxDescRunes)
	}

	if len(doc.Cards) == 0 {
		add("the file has no cards")
	}
	if len(doc.Cards) > limits.MaxCards {
		return Document{}, invalid("the file has more than %d cards", limits.MaxCards)
	}

	cards := make([]Card, 0, len(doc.Cards))
	for i, card := range doc.Cards {
		row := i + 1
		question, answer, problem := sides(card)
		if problem != "" {
			add("card %d: %s", row, problem)
		}
		image := strings.TrimSpace(card.Image)
		if image != "" {
			if !allowImages {
				add("card %d: images can only be imported from a zip archive", row)
			} else if !imagePath.MatchString(image) {
				add("card %d: image must be a file in the images folder of the archive", row)
			}
		}
		cards = append(cards, Card{Question: question, Answer: answer, Front: card.Front, Back: card.Back, Image: image})
	}

	if len(problems) > 0 {
		return Document{}, &Error{Problems: problems}
	}
	return Document{
		Format:  DocumentFormat,
		Version: DocumentVersion,
		Deck:    Deck{Name: name, Description: description},
		Cards:   cards,
	}, nil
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
