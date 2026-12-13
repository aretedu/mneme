package app

import (
	"context"
	"log/slog"
	"uuid"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	cardsv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/cards/v1"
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
	cardsv1.UnimplementedUserDataServiceServer

	decks   deckRemover
	cards   cardCounter
	plugins pluginForgetter
	events  eventEraser
}

func (u userData) DeleteUserData(
	ctx context.Context, req *cardsv1.DeleteUserDataRequest,
) (*cardsv1.DeleteUserDataResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil || userID == uuid.Nil() {
		return nil, status.Errorf(codes.InvalidArgument, "invalid user id %q", req.GetUserId())
	}

	cards, err := u.cards.Count(ctx, userID)
	if err != nil {
		return nil, err
	}

	decks, err := u.decks.DeleteAllForUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	if u.plugins != nil {
		if err := u.plugins.DeleteUser(ctx, userID); err != nil {
			return nil, err
		}
	}

	if u.events != nil {
		if _, err := u.events.DeleteUser(ctx, userID); err != nil {
			return nil, err
		}
	}

	slog.InfoContext(ctx, "user data deleted", "user_id", userID.String(), "decks", decks, "cards", cards)

	return &cardsv1.DeleteUserDataResponse{Decks: int64(decks), Cards: int64(cards)}, nil
}
