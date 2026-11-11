package domain

import (
	"strings"
	"time"
	"unicode/utf8"
	"uuid"
)

const MaxFieldRunes = 5000

type Card struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	DeckID    uuid.UUID
	Title     string
	Content   string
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
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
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
