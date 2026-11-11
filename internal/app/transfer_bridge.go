package app

import (
	"context"
	"errors"
	"io"
	"uuid"

	"github.com/aretedu/mneme-cards/internal/cards"
	"github.com/aretedu/mneme-cards/internal/cards/adapter/out/storage"
	cardsusecase "github.com/aretedu/mneme-cards/internal/cards/usecase"
	"github.com/aretedu/mneme-cards/internal/decks"
	decksdomain "github.com/aretedu/mneme-cards/internal/decks/domain"
	transfer "github.com/aretedu/mneme-cards/internal/transfer/usecase"
)

type transferDecks struct {
	decks *decks.Module
}

var _ transfer.Decks = transferDecks{}

func (t transferDecks) Get(ctx context.Context, userID, deckID uuid.UUID) (transfer.Deck, error) {
	deck, err := t.decks.Get(ctx, userID, deckID)
	if errors.Is(err, decksdomain.ErrNotFound) {
		return transfer.Deck{}, transfer.ErrNotFound
	}
	if err != nil {
		return transfer.Deck{}, err
	}
	return transfer.Deck{ID: deck.ID, Name: deck.Name, Description: deck.Description}, nil
}

func (t transferDecks) Create(ctx context.Context, userID uuid.UUID, name, description string) (transfer.Deck, error) {
	deck, err := t.decks.Create(ctx, userID, name, description)
	if err != nil {
		return transfer.Deck{}, err
	}
	return transfer.Deck{ID: deck.ID, Name: deck.Name, Description: deck.Description}, nil
}

func (t transferDecks) Delete(ctx context.Context, userID, deckID uuid.UUID) error {
	return t.decks.Delete(ctx, userID, deckID)
}

type transferCards struct {
	cards *cards.Module
}

var _ transfer.Cards = transferCards{}

func (t transferCards) List(ctx context.Context, userID, deckID uuid.UUID) ([]transfer.Card, error) {
	list, err := t.cards.List(ctx, userID, cardsusecase.ListFilter{DeckID: &deckID})
	if err != nil {
		return nil, err
	}
	out := make([]transfer.Card, 0, len(list))
	for _, card := range list {
		item := transfer.Card{ID: card.ID, Title: card.Title, Content: card.Content}
		if card.Image != nil {
			item.ImageType = card.Image.ContentType
		}
		out = append(out, item)
	}
	return out, nil
}

func (t transferCards) CreateMany(ctx context.Context, userID, deckID uuid.UUID, items []transfer.NewCard) (int, error) {
	converted := make([]cardsusecase.NewCard, 0, len(items))
	for _, item := range items {
		card := cardsusecase.NewCard{Title: item.Title, Content: item.Content}
		if item.Image != nil {
			card.Image = &cardsusecase.Picture{Data: item.Image.Data, ContentType: item.Image.ContentType, Width: item.Image.Width, Height: item.Image.Height}
		}
		converted = append(converted, card)
	}
	return t.cards.CreateMany(ctx, userID, deckID, converted)
}

func (t transferCards) OpenImage(ctx context.Context, userID, cardID uuid.UUID) (io.ReadCloser, error) {
	body, _, err := t.cards.OpenImage(ctx, userID, cardID)
	return body, err
}

type transferImages struct {
	processor storage.Processor
}

var _ transfer.Images = transferImages{}

func (t transferImages) Normalize(r io.Reader) (transfer.Picture, error) {
	picture, err := t.processor.Normalize(r)
	if err != nil {
		return transfer.Picture{}, err
	}
	return transfer.Picture{Data: picture.Data, ContentType: picture.ContentType, Width: picture.Width, Height: picture.Height}, nil
}
