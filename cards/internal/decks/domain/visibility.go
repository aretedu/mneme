package domain

import (
	"time"
	"uuid"
)

type Visibility string

const (
	Private Visibility = "private"
	Shared  Visibility = "shared"
	Public  Visibility = "public"
)

func ParseVisibility(raw string) (Visibility, error) {
	switch v := Visibility(raw); v {
	case Private, Shared, Public:
		return v, nil
	}

	return "", &ValidationError{Message: "visibility must be one of private, shared, public"}
}

type Origin struct {
	DeckID   uuid.UUID
	AuthorID uuid.UUID
}

func (d *Deck) SetVisibility(v Visibility, token string, now time.Time) error {
	switch v {
	case Private:
		d.ShareToken = ""
		d.PublishedAt = nil
	case Shared:
		if d.ShareToken == "" {
			if token == "" {
				return &ValidationError{Message: "share token is required"}
			}

			d.ShareToken = token
		}

		d.PublishedAt = nil
	case Public:
		d.ShareToken = ""
		if d.Visibility != Public || d.PublishedAt == nil {
			published := now
			d.PublishedAt = &published
		}
	default:
		return &ValidationError{Message: "visibility must be one of private, shared, public"}
	}

	d.Visibility = v
	d.UpdatedAt = now

	return nil
}

func (d *Deck) RotateShareToken(token string, now time.Time) error {
	if d.Visibility != Shared {
		return &ValidationError{Message: "only shared decks have a share link"}
	}

	if token == "" || token == d.ShareToken {
		return &ValidationError{Message: "a new share token is required"}
	}

	d.ShareToken = token
	d.UpdatedAt = now

	return nil
}

func (d Deck) Listed() bool {
	return d.Visibility == Public
}

func NewCopy(id, userID uuid.UUID, source Deck, now time.Time) (Deck, error) {
	deck, err := NewDeck(id, userID, source.Name, source.Description, now)
	if err != nil {
		return Deck{}, err
	}

	author := source.UserID
	if source.Origin != nil {
		author = source.Origin.AuthorID
	}

	deck.Origin = &Origin{DeckID: source.ID, AuthorID: author}

	return deck, nil
}
