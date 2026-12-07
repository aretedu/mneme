package domain

import (
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	document "github.com/aretedu/mneme-cards/internal/content"
)

const MaxFieldRunes = 5000

type Card struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	DeckID    uuid.UUID
	Title     string
	Content   string
	Front     document.Document
	Back      document.Document
	CreatedAt time.Time
	UpdatedAt time.Time
	Image     *Image
}

func NewCard(id, userID, deckID uuid.UUID, title, content string, now time.Time) (Card, error) {
	if id == uuid.Nil() {
		return Card{}, &ValidationError{Message: "id is required"}
	}

	if userID == uuid.Nil() {
		return Card{}, &ValidationError{Message: "user id is required"}
	}

	if deckID == uuid.Nil() {
		return Card{}, &ValidationError{Message: "deck id is required"}
	}

	cleanTitle, cleanContent, err := normalize(title, content)
	if err != nil {
		return Card{}, err
	}

	return Card{
		ID:        id,
		UserID:    userID,
		DeckID:    deckID,
		Title:     cleanTitle,
		Content:   cleanContent,
		Front:     document.FromText(cleanTitle),
		Back:      document.FromText(cleanContent),
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

type Sides struct {
	Front document.Document
	Back  document.Document
}

func NewRichCard(id, userID, deckID uuid.UUID, sides Sides, plugins document.Plugins, now time.Time) (Card, error) {
	switch {
	case id == uuid.Nil():
		return Card{}, &ValidationError{Message: "id is required"}
	case userID == uuid.Nil():
		return Card{}, &ValidationError{Message: "user id is required"}
	}

	card := Card{ID: id, UserID: userID, CreatedAt: now}
	if err := card.EditRich(deckID, sides, plugins, now); err != nil {
		return Card{}, err
	}

	return card, nil
}

func (c *Card) EditRich(deckID uuid.UUID, sides Sides, plugins document.Plugins, now time.Time) error {
	if deckID == uuid.Nil() {
		return &ValidationError{Message: "deck id is required"}
	}

	front, err := normalizeSide("front", sides.Front, plugins)
	if err != nil {
		return err
	}

	back, err := normalizeSide("back", sides.Back, plugins)
	if err != nil {
		return err
	}

	title, body := document.Plain(front, plugins), document.Plain(back, plugins)
	if utf8.RuneCountInString(title) > MaxFieldRunes || utf8.RuneCountInString(body) > MaxFieldRunes {
		return &ValidationError{Message: "card text is too long"}
	}

	c.DeckID, c.Front, c.Back, c.Title, c.Content, c.UpdatedAt = deckID, front, back, title, body, now

	return nil
}

func normalizeSide(name string, doc document.Document, plugins document.Plugins) (document.Document, error) {
	out, err := document.Normalize(doc, plugins, document.DefaultLimits())
	if err != nil {
		return document.Document{}, &ValidationError{Message: name + ": " + err.Error()}
	}

	if document.Empty(out) || strings.TrimSpace(document.Plain(out, plugins)) == "" {
		return document.Document{}, &ValidationError{Message: name + " has nothing to show"}
	}

	return out, nil
}

func (c *Card) Edit(deckID uuid.UUID, title, content string, now time.Time) error {
	if deckID == uuid.Nil() {
		return &ValidationError{Message: "deck id is required"}
	}

	cleanTitle, cleanContent, err := normalize(title, content)
	if err != nil {
		return err
	}

	c.DeckID = deckID
	c.Title = cleanTitle
	c.Content = cleanContent
	c.Front = document.FromText(cleanTitle)
	c.Back = document.FromText(cleanContent)
	c.UpdatedAt = now

	return nil
}

func normalize(title, content string) (string, string, error) {
	title = strings.TrimSpace(title)
	content = strings.TrimSpace(content)

	switch {
	case title == "":
		return "", "", &ValidationError{Message: "title is required"}
	case content == "":
		return "", "", &ValidationError{Message: "content is required"}
	case utf8.RuneCountInString(title) > MaxFieldRunes:
		return "", "", &ValidationError{Message: "title is too long"}
	case utf8.RuneCountInString(content) > MaxFieldRunes:
		return "", "", &ValidationError{Message: "content is too long"}
	}

	return title, content, nil
}
