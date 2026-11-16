package format

import (
	"fmt"
	"strings"
	"unicode/utf8"
	"uuid"
)

type EditCard struct {
	ID       uuid.UUID
	Question string
	Answer   string
	Image    uuid.UUID
}

type Edit struct {
	Name        string
	Description string
	Cards       []EditCard
}

func ValidateEdit(doc Document, limits Limits) (Edit, error) {
	var problems []string
	add := func(format string, args ...any) {
		problems = append(problems, fmt.Sprintf(format, args...))
	}

	name, ok := cleanText(doc.Deck.Name)
	switch {
	case !ok:
		add("deck name is not valid text")
	case name == "":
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

	seen := make(map[uuid.UUID]int, len(doc.Cards))
	cards := make([]EditCard, 0, len(doc.Cards))
	for i, card := range doc.Cards {
		row := i + 1
		item := EditCard{}
		question, okQ := cleanText(card.Question)
		answer, okA := cleanText(card.Answer)
		switch {
		case !okQ || !okA:
			add("card %d: not valid text", row)
		case question == "":
			add("card %d: question is empty", row)
		case answer == "":
			add("card %d: answer is empty", row)
		case utf8.RuneCountInString(question) > MaxFieldRunes:
			add("card %d: question is longer than %d characters", row, MaxFieldRunes)
		case utf8.RuneCountInString(answer) > MaxFieldRunes:
			add("card %d: answer is longer than %d characters", row, MaxFieldRunes)
		}
		item.Question, item.Answer = question, answer

		if raw := strings.TrimSpace(card.ID); raw != "" {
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
		if raw := strings.TrimSpace(card.Image); raw != "" {
			image, err := uuid.Parse(raw)
			switch {
			case err != nil || image == uuid.Nil():
				add("card %d: image %q is not valid", row, raw)
			case item.ID == uuid.Nil():
				add("card %d: a new card cannot take a photo here; add it on the card", row)
			default:
				item.Image = image
			}
		}
		cards = append(cards, item)
	}

	if len(problems) > 0 {
		return Edit{}, &Error{Problems: problems}
	}
	return Edit{Name: name, Description: description, Cards: cards}, nil
}
