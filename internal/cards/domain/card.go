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
	Title     string
	Content   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewCard(id, userID uuid.UUID, title, content string, now time.Time) (Card, error) {
	if id == uuid.Nil() {
		return Card{}, &ValidationError{Message: "id is required"}
	}
	if userID == uuid.Nil() {
		return Card{}, &ValidationError{Message: "user id is required"}
	}
	cleanTitle, cleanContent, err := normalize(title, content)
	if err != nil {
		return Card{}, err
	}
	return Card{
		ID:        id,
		UserID:    userID,
		Title:     cleanTitle,
		Content:   cleanContent,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

func (c *Card) Edit(title, content string, now time.Time) error {
	cleanTitle, cleanContent, err := normalize(title, content)
	if err != nil {
		return err
	}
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
