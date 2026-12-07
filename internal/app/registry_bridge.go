package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"
	"uuid"

	"github.com/aretedu/mneme-cards/internal/cards"
	cardsdomain "github.com/aretedu/mneme-cards/internal/cards/domain"
	"github.com/aretedu/mneme-cards/internal/decks"
	decksdomain "github.com/aretedu/mneme-cards/internal/decks/domain"
	"github.com/aretedu/mneme-cards/internal/plugins"
	registry "github.com/aretedu/mneme-cards/internal/registry/usecase"
	usersv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/users/v1"
)

type registryDecks struct {
	decks *decks.Module
}

var _ registry.Decks = registryDecks{}

func (r registryDecks) Public(ctx context.Context, id uuid.UUID) (registry.Deck, error) {
	deck, err := r.decks.Public(ctx, id)
	if errors.Is(err, decksdomain.ErrNotFound) {
		return registry.Deck{}, registry.ErrNotFound
	}

	if err != nil {
		return registry.Deck{}, err
	}

	return toRegistryDeck(deck), nil
}

func (r registryDecks) Shared(ctx context.Context, token string) (registry.Deck, error) {
	deck, err := r.decks.Shared(ctx, token)
	if errors.Is(err, decksdomain.ErrNotFound) {
		return registry.Deck{}, registry.ErrNotFound
	}

	if err != nil {
		return registry.Deck{}, err
	}

	return toRegistryDeck(deck), nil
}

func (r registryDecks) ListPublic(ctx context.Context, query string, limit, offset int) ([]registry.Deck, error) {
	list, err := r.decks.ListPublic(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}

	out := make([]registry.Deck, 0, len(list))
	for _, deck := range list {
		out = append(out, toRegistryDeck(deck))
	}

	return out, nil
}

func (r registryDecks) CreateCopy(ctx context.Context, userID uuid.UUID, source registry.Deck) (uuid.UUID, error) {
	src := decksdomain.Deck{ID: source.ID, UserID: source.OwnerID, Name: source.Name, Description: source.Description}
	if source.Origin != nil {
		src.Origin = &decksdomain.Origin{DeckID: source.Origin.DeckID, AuthorID: source.Origin.AuthorID}
	}

	deck, err := r.decks.CreateCopy(ctx, userID, src)
	if err != nil {
		return uuid.UUID{}, err
	}

	return deck.ID, nil
}

func (r registryDecks) CountCopy(ctx context.Context, sourceID uuid.UUID) error {
	return r.decks.CountCopy(ctx, sourceID)
}

func (r registryDecks) Delete(ctx context.Context, userID, deckID uuid.UUID) error {
	return r.decks.Delete(ctx, userID, deckID)
}

func toRegistryDeck(deck decksdomain.Deck) registry.Deck {
	out := registry.Deck{
		ID:          deck.ID,
		OwnerID:     deck.UserID,
		Name:        deck.Name,
		Description: deck.Description,
		PublishedAt: deck.PublishedAt,
		Copies:      deck.Copies,
	}
	if deck.Origin != nil {
		out.Origin = &registry.Origin{DeckID: deck.Origin.DeckID, AuthorID: deck.Origin.AuthorID}
	}

	return out
}

type registryCards struct {
	cards *cards.Module
}

var _ registry.Cards = registryCards{}

func (r registryCards) List(ctx context.Context, deckID uuid.UUID) ([]registry.Card, error) {
	list, err := r.cards.ListDeck(ctx, deckID)
	if err != nil {
		return nil, err
	}

	out := make([]registry.Card, 0, len(list))
	for _, card := range list {
		item := registry.Card{ID: card.ID, Title: card.Title, Content: card.Content, Front: card.Front, Back: card.Back}
		if card.Image != nil {
			item.Image = &registry.Image{ID: card.Image.ID, Width: card.Image.Width, Height: card.Image.Height}
		}

		out = append(out, item)
	}

	return out, nil
}

func (r registryCards) Count(ctx context.Context, deckIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	return r.cards.CountByDecks(ctx, deckIDs)
}

func (r registryCards) Copy(ctx context.Context, fromDeckID, toUserID, toDeckID uuid.UUID) (int, error) {
	count, err := r.cards.CopyDeck(ctx, fromDeckID, toUserID, toDeckID)
	if errors.Is(err, cardsdomain.ErrStorageFull) {
		return 0, fmt.Errorf("%w: %w", registry.ErrStorageFull, err)
	}

	return count, err
}

func (r registryCards) OpenImage(
	ctx context.Context, deckID, cardID uuid.UUID,
) (io.ReadCloser, registry.ImageInfo, error) {
	body, image, err := r.cards.OpenDeckImage(ctx, deckID, cardID)
	if errors.Is(err, cardsdomain.ErrNotFound) || errors.Is(err, cardsdomain.ErrImageNotFound) {
		return nil, registry.ImageInfo{}, registry.ErrImageNotFound
	}

	if err != nil {
		return nil, registry.ImageInfo{}, err
	}

	return body, registry.ImageInfo{ContentType: image.ContentType, Size: image.Size}, nil
}

type registryAuthors struct {
	client  usersv1.UserServiceClient
	timeout time.Duration
}

var _ registry.Authors = registryAuthors{}

func (r registryAuthors) Lookup(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]registry.Author, error) {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	raw := make([]string, 0, len(ids))
	for _, id := range ids {
		raw = append(raw, id.String())
	}

	resp, err := r.client.BatchGetUsers(ctx, &usersv1.BatchGetUsersRequest{Ids: raw})
	if err != nil {
		return nil, fmt.Errorf("batch get users: %w", err)
	}

	out := make(map[uuid.UUID]registry.Author, len(resp.GetUsers()))
	for _, user := range resp.GetUsers() {
		id, err := uuid.Parse(user.GetId())
		if err != nil {
			continue
		}

		out[id] = registry.Author{ID: id, DisplayName: user.GetDisplayName(), AvatarURL: user.GetAvatarUrl()}
	}

	return out, nil
}

type registryPlugins struct {
	plugins *plugins.Module
}

var _ registry.Plugins = registryPlugins{}

func (r registryPlugins) Published(ctx context.Context, userID uuid.UUID, query string) ([]registry.Plugin, error) {
	list, err := r.plugins.Listing(ctx, userID, query)
	if err != nil {
		return nil, err
	}

	out := make([]registry.Plugin, 0, len(list))
	for _, l := range list {
		p := l.Manifest

		placements := make([]string, 0, len(p.Placements))
		for _, pl := range p.Placements {
			placements = append(placements, string(pl))
		}

		out = append(out, registry.Plugin{
			ID: p.ID, Version: p.Version, Name: p.Name, Description: p.Description, Author: p.Author,
			Builtin: p.Builtin, Placements: placements, Installed: l.Installed,
		})
	}

	return out, nil
}
