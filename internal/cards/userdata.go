package cards

import (
	"context"
	"log/slog"
	"uuid"
)

type deckRemover interface {
	DeleteAllForUser(ctx context.Context, userID uuid.UUID) (int, error)
}

type cardCounter interface {
	Count(ctx context.Context, userID uuid.UUID) (int, error)
}

type pluginForgetter interface {
	DeleteUser(ctx context.Context, userID uuid.UUID) error
}

type eventEraser interface {
	DeleteUser(ctx context.Context, userID uuid.UUID) (int64, error)
}

type userData struct {
	decks   deckRemover
	cards   cardCounter
	plugins pluginForgetter
	events  eventEraser
}

type Deleted struct {
	Decks int
	Cards int
}

func (u userData) Delete(ctx context.Context, userID uuid.UUID) (Deleted, error) {
	cards, err := u.cards.Count(ctx, userID)
	if err != nil {
		return Deleted{}, err
	}

	decks, err := u.decks.DeleteAllForUser(ctx, userID)
	if err != nil {
		return Deleted{}, err
	}

	if u.plugins != nil {
		if err := u.plugins.DeleteUser(ctx, userID); err != nil {
			return Deleted{}, err
		}
	}

	if u.events != nil {
		if _, err := u.events.DeleteUser(ctx, userID); err != nil {
			return Deleted{}, err
		}
	}

	slog.InfoContext(ctx, "user data deleted", "user_id", userID.String(), "decks", decks, "cards", cards)

	return Deleted{Decks: decks, Cards: cards}, nil
}
