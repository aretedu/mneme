package domain

import (
	"strings"
	"time"
	"unicode/utf8"
	"uuid"
)

const (
	MaxNameRunes        = 200
	MaxDescriptionRunes = 5000
)

type Deck struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	Name        string
	Description string
	Visibility  Visibility
	ShareToken  string
	PublishedAt *time.Time
	Origin      *Origin
	Copies      int
	FolderID    *uuid.UUID
	AILocked    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewDeck(id, userID uuid.UUID, name, description string, now time.Time) (Deck, error) {
	if id == uuid.Nil() {
		return Deck{}, &ValidationError{Message: "id is required"}
	}

	if userID == uuid.Nil() {
		return Deck{}, &ValidationError{Message: "user id is required"}
	}

	cleanName, cleanDescription, err := normalize(name, description)
	if err != nil {
		return Deck{}, err
	}

	return Deck{
		ID:          id,
		UserID:      userID,
		Name:        cleanName,
		Description: cleanDescription,
		Visibility:  Private,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

func (d *Deck) Edit(name, description string, now time.Time) error {
	cleanName, cleanDescription, err := normalize(name, description)
	if err != nil {
		return err
	}

	d.Name = cleanName
	d.Description = cleanDescription
	d.UpdatedAt = now

	return nil
}

func normalize(name, description string) (string, string, error) {
	name = strings.TrimSpace(name)
	description = strings.TrimSpace(description)

	switch {
	case name == "":
		return "", "", &ValidationError{Message: "name is required"}
	case utf8.RuneCountInString(name) > MaxNameRunes:
		return "", "", &ValidationError{Message: "name is too long"}
	case utf8.RuneCountInString(description) > MaxDescriptionRunes:
		return "", "", &ValidationError{Message: "description is too long"}
	}

	return name, description, nil
}
