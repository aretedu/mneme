package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"uuid"

	"github.com/aretedu/mneme-cards/internal/cards"
	"github.com/aretedu/mneme-cards/internal/cards/adapter/out/processor"
	cardsdomain "github.com/aretedu/mneme-cards/internal/cards/domain"
	cardsusecase "github.com/aretedu/mneme-cards/internal/cards/usecase"
	"github.com/aretedu/mneme-cards/internal/decks"
	decksdomain "github.com/aretedu/mneme-cards/internal/decks/domain"
	"github.com/aretedu/mneme-cards/internal/transfer/format"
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

func (t transferDecks) Update(ctx context.Context, userID, deckID uuid.UUID, name, description string) (transfer.Deck, error) {
	deck, err := t.decks.Update(ctx, userID, deckID, name, description)
	if errors.Is(err, decksdomain.ErrNotFound) {
		return transfer.Deck{}, transfer.ErrNotFound
	}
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
		item := transfer.Card{ID: card.ID, Title: card.Title, Content: card.Content, Front: card.Front, Back: card.Back}
		if card.Image != nil {
			item.ImageType = card.Image.ContentType
			item.ImageFile = card.Image.FileID
		}
		out = append(out, item)
	}
	return out, nil
}

func (t transferCards) CreateMany(ctx context.Context, userID, deckID uuid.UUID, items []transfer.NewCard) (int, error) {
	converted := make([]cardsusecase.NewCard, 0, len(items))
	for _, item := range items {
		card := cardsusecase.NewCard{Title: item.Title, Content: item.Content, Front: item.Front, Back: item.Back}
		if item.Image != nil {
			card.Image = &cardsusecase.Picture{Data: item.Image.Data, ContentType: item.Image.ContentType, Width: item.Image.Width, Height: item.Image.Height}
		}
		converted = append(converted, card)
	}
	count, err := t.cards.CreateMany(ctx, userID, deckID, converted)
	if errors.Is(err, cardsdomain.ErrStorageFull) {
		return 0, fmt.Errorf("%w: %w", transfer.ErrStorageFull, err)
	}
	return count, err
}

func (t transferCards) Apply(ctx context.Context, userID, deckID uuid.UUID, changes transfer.Changes) error {
	converted := cardsusecase.DeckChanges{Delete: changes.Delete, DropImages: changes.DropImages}
	for _, item := range changes.Create {
		converted.Create = append(converted.Create, cardsusecase.NewCard{Title: item.Title, Content: item.Content, Front: item.Front, Back: item.Back})
	}
	for _, item := range changes.Update {
		converted.Update = append(converted.Update, cardsusecase.CardEdit{ID: item.ID, Title: item.Title, Content: item.Content, Front: item.Front, Back: item.Back})
	}
	err := t.cards.ApplyDeck(ctx, userID, deckID, converted)
	if validation, ok := errors.AsType[*cardsdomain.ValidationError](err); ok {
		return &format.Error{Problems: []string{validation.Message}}
	}
	if errors.Is(err, cardsdomain.ErrNotFound) {
		return transfer.ErrStale
	}
	return err
}

func (t transferCards) OpenImage(ctx context.Context, userID, cardID uuid.UUID) (io.ReadCloser, error) {
	body, _, err := t.cards.OpenImage(ctx, userID, cardID)
	return body, err
}

type transferImages struct {
	processor processor.Processor
}

var _ transfer.Images = transferImages{}

func (t transferImages) Normalize(r io.Reader) (transfer.Picture, error) {
	picture, err := t.processor.Normalize(r)
	if err != nil {
		return transfer.Picture{}, err
	}
	return transfer.Picture{Data: picture.Data, ContentType: picture.ContentType, Width: picture.Width, Height: picture.Height}, nil
}
