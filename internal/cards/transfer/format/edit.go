package format

import (
	"fmt"
	"strings"
	"unicode/utf8"
	"uuid"

	"github.com/aretedu/mneme/internal/cards/content"
	"github.com/aretedu/mneme/kit/fetch"
)

type ImageRef struct {
	File uuid.UUID
	URL  string
}

func (r ImageRef) Empty() bool {
	return r.File == uuid.Nil() && r.URL == ""
}

func (r ImageRef) String() string {
	if r.URL != "" {
		return r.URL
	}

	if r.File != uuid.Nil() {
		return r.File.String()
	}

	return ""
}

func ParseImage(raw string) (ImageRef, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ImageRef{}, nil
	}

	if id, err := uuid.Parse(raw); err == nil {
		if id == uuid.Nil() {
			return ImageRef{}, fmt.Errorf("image %q is not valid", raw)
		}

		return ImageRef{File: id}, nil
	}

	if err := fetch.Valid(raw); err != nil {
		return ImageRef{}, fmt.Errorf("image must be a library file id or a public https link: %s", err.Error())
	}

	return ImageRef{URL: raw}, nil
}

type EditCard struct {
	ID       uuid.UUID
	Question string
	Answer   string
	Front    *content.Document
	Back     *content.Document
	Image    ImageRef
}

type Edit struct {
	Name        string
	Description string
	Cards       []EditCard
}

func (e Edit) Links() int {
	seen := map[string]bool{}

	for _, card := range e.Cards {
		if card.Image.URL != "" {
			seen[card.Image.URL] = true
		}
	}

	return len(seen)
}

type mode int

const (
	importing mode = iota
	editing
)

func Validate(doc Document, limits Limits) (Edit, error) {
	return validate(doc, limits, importing)
}

func ValidateEdit(doc Document, limits Limits) (Edit, error) {
	return validate(doc, limits, editing)
}

func validate(doc Document, limits Limits, m mode) (Edit, error) {
	var problems []string
	add := func(format string, args ...any) {
		problems = append(problems, fmt.Sprintf(format, args...))
	}

	name, ok := cleanText(doc.Deck.Name)
	switch {
	case !ok:
		add("deck name is not valid text")
	case name == "" && m == editing:
		add("deck name is empty")
	case utf8.RuneCountInString(name) > MaxNameRunes:
		add("deck name is longer than %d characters", MaxNameRunes)
	}

	description, ok := cleanText(doc.Deck.Description)
	if !ok {
		add("deck description is not valid text")
	} else if utf8.RuneCountInString(description) > MaxDescRunes {
		add("deck description is longer than %d characters", MaxDescRunes)
	}

	if len(doc.Cards) > limits.MaxCards {
		return Edit{}, invalid("the deck has more than %d cards", limits.MaxCards)
	}

	if len(doc.Cards) == 0 && m == importing {
		add("the file has no cards")
	}

	seen := make(map[uuid.UUID]int, len(doc.Cards))

	cards := make([]EditCard, 0, len(doc.Cards))
	for i, card := range doc.Cards {
		row := i + 1
		item := EditCard{}

		question, answer, problem := sides(card)
		if problem != "" {
			add("card %d: %s", row, problem)
		}

		item.Question, item.Answer, item.Front, item.Back = question, answer, card.Front, card.Back

		if raw := strings.TrimSpace(card.ID); raw != "" && m == editing {
			id, err := uuid.Parse(raw)
			switch {
			case err != nil || id == uuid.Nil():
				add("card %d: id %q is not valid; remove it to add a new card", row, raw)
			case seen[id] > 0:
				add("card %d: id is already used by card %d", row, seen[id])
			default:
				seen[id] = row
				item.ID = id
			}
		}

		image, err := ParseImage(card.Image)
		if err != nil {
			add("card %d: %s", row, err.Error())
		}

		item.Image = image
		cards = append(cards, item)
	}

	edit := Edit{Name: name, Description: description, Cards: cards}
	if links := edit.Links(); links > limits.MaxLinks {
		add("the deck links %d different images, at most %d are allowed at once", links, limits.MaxLinks)
	}

	if len(problems) > 0 {
		return Edit{}, &Error{Problems: problems}
	}

	return edit, nil
}
