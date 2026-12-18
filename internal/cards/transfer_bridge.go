package cards

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"uuid"

	"github.com/aretedu/mneme/internal/cards/cards"
	"github.com/aretedu/mneme/internal/cards/cards/adapter/out/drive"
	"github.com/aretedu/mneme/internal/cards/cards/adapter/out/processor"
	cardsdomain "github.com/aretedu/mneme/internal/cards/cards/domain"
	cardsusecase "github.com/aretedu/mneme/internal/cards/cards/usecase"
	"github.com/aretedu/mneme/internal/cards/decks"
	decksdomain "github.com/aretedu/mneme/internal/cards/decks/domain"
	"github.com/aretedu/mneme/internal/cards/review"
	"github.com/aretedu/mneme/internal/cards/transfer/format"
	transfer "github.com/aretedu/mneme/internal/cards/transfer/usecase"
	"github.com/aretedu/mneme/kit/fetch"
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

	return transfer.Deck{
		ID: deck.ID, Name: deck.Name, Description: deck.Description, FolderID: deck.FolderID, Locked: deck.AILocked,
	}, nil
}

func (t transferDecks) SetAILock(ctx context.Context, userID, deckID uuid.UUID, locked bool) error {
	_, err := t.decks.SetAILock(ctx, userID, deckID, locked)
	return err
}

func (t transferDecks) Create(
	ctx context.Context, userID uuid.UUID, name, description string, folderID *uuid.UUID,
) (transfer.Deck, error) {
	deck, err := t.decks.Create(ctx, userID, name, description)
	if err != nil {
		return transfer.Deck{}, err
	}

	if folderID != nil {
		if deck, err = t.decks.Move(ctx, userID, deck.ID, folderID); err != nil {
			if cleanupErr := t.decks.Delete(context.WithoutCancel(ctx), userID, deck.ID); cleanupErr != nil {
				return transfer.Deck{}, errors.Join(err, cleanupErr)
			}

			if validation, ok := errors.AsType[*decksdomain.ValidationError](err); ok {
				return transfer.Deck{}, &format.Error{Problems: []string{validation.Message}}
			}

			return transfer.Deck{}, err
		}
	}

	return transfer.Deck{ID: deck.ID, Name: deck.Name, Description: deck.Description}, nil
}

func (t transferDecks) Update(
	ctx context.Context, userID, deckID uuid.UUID, name, description string,
) (transfer.Deck, error) {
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

func (t transferCards) Move(
	ctx context.Context, userID, fromDeckID, toDeckID uuid.UUID, cardIDs []uuid.UUID,
) (int, error) {
	return t.cards.MoveMany(ctx, userID, fromDeckID, toDeckID, cardIDs)
}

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

func (t transferCards) CreateMany(
	ctx context.Context, userID, deckID uuid.UUID, items []transfer.NewCard,
) (int, error) {
	converted := make([]cardsusecase.NewCard, 0, len(items))
	for _, item := range items {
		card := cardsusecase.NewCard{Title: item.Title, Content: item.Content, Front: item.Front, Back: item.Back}
		if item.Image != nil {
			card.Image = &cardsusecase.Picture{
				Data: item.Image.Data, ContentType: item.Image.ContentType, Width: item.Image.Width,
				Height: item.Image.Height,
			}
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
		card := cardsusecase.NewCard{Title: item.Title, Content: item.Content, Front: item.Front, Back: item.Back}
		if item.Image != nil {
			card.Image = &cardsusecase.Picture{
				Data: item.Image.Data, ContentType: item.Image.ContentType, Width: item.Image.Width,
				Height: item.Image.Height,
			}
		}

		converted.Create = append(converted.Create, card)
	}

	for _, item := range changes.Images {
		p := item.Picture
		converted.Images = append(converted.Images, cardsusecase.CardPicture{
			CardID:  item.CardID,
			Picture: cardsusecase.Picture{Data: p.Data, ContentType: p.ContentType, Width: p.Width, Height: p.Height},
		})
	}

	for _, item := range changes.Update {
		converted.Update = append(converted.Update, cardsusecase.CardEdit{
			ID: item.ID, Title: item.Title, Content: item.Content, Front: item.Front, Back: item.Back,
		})
	}

	err := t.cards.ApplyDeck(ctx, userID, deckID, converted)
	if errors.Is(err, cardsdomain.ErrStorageFull) {
		return fmt.Errorf("%w: %w", transfer.ErrStorageFull, err)
	}

	if validation, ok := errors.AsType[*cardsdomain.ValidationError](err); ok {
		return &format.Error{Problems: []string{validation.Message}}
	}

	if errors.Is(err, cardsdomain.ErrNotFound) {
		return transfer.ErrStale
	}

	return err
}

type transferImages struct {
	processor processor.Processor
	files     drive.Files
	fetcher   *fetch.Client
}

var _ transfer.Images = transferImages{}

func (t transferImages) Normalize(r io.Reader) (transfer.Picture, error) {
	picture, err := t.processor.Normalize(r)
	if imageErr, ok := errors.AsType[*cardsdomain.ImageError](err); ok {
		return transfer.Picture{}, &transfer.ImageProblemError{Message: imageErr.Message}
	}

	if err != nil {
		return transfer.Picture{}, err
	}

	return transfer.Picture{
		Data: picture.Data, ContentType: picture.ContentType, Width: picture.Width, Height: picture.Height,
	}, nil
}

func (t transferImages) OpenLibrary(ctx context.Context, userID, fileID uuid.UUID) (io.ReadCloser, error) {
	body, err := t.files.Open(ctx, userID, fileID)
	if errors.Is(err, cardsdomain.ErrImageNotFound) {
		return nil, &transfer.ImageProblemError{Message: "the file is not in your library"}
	}

	return body, err
}

func (t transferImages) Download(ctx context.Context, url string) ([]byte, error) {
	file, err := t.fetcher.Get(ctx, url, func(contentType string) bool {
		return strings.HasPrefix(contentType, "image/")
	})
	for _, known := range []error{
		fetch.ErrURL, fetch.ErrBlocked, fetch.ErrTooLarge, fetch.ErrType, fetch.ErrUnreached,
	} {
		if errors.Is(err, known) {
			return nil, &transfer.ImageProblemError{Message: err.Error()}
		}
	}

	if err != nil {
		return nil, err
	}

	return file.Data, nil
}

type transferReview struct {
	review *review.Module
}

var _ transfer.ReviewSettings = transferReview{}

func (t transferReview) Copy(ctx context.Context, userID, fromDeckID, toDeckID uuid.UUID) error {
	return t.review.CopySettings(ctx, userID, fromDeckID, toDeckID)
}
