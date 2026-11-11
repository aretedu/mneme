package cards

import (
	"context"
	"io"
	"net/http"
	"time"
	"uuid"

	"github.com/aretedu/mneme-cards/internal/cards/adapter/in/rest"
	"github.com/aretedu/mneme-cards/internal/cards/adapter/out/postgres"
	"github.com/aretedu/mneme-cards/internal/cards/config"
	"github.com/aretedu/mneme-cards/internal/cards/domain"
	"github.com/aretedu/mneme-cards/internal/cards/usecase"
)

type Module struct {
	service *usecase.Service
	rest    *rest.Handler
}

func New(cfg config.Config, db postgres.Querier, decks usecase.Decks, blobs usecase.Blobs, images usecase.ImageProcessor) (*Module, error) {
	return NewWith(cfg, postgres.NewRepository(db), decks, blobs, images, time.Now)
}

func NewWith(cfg config.Config, repo usecase.Repository, decks usecase.Decks, blobs usecase.Blobs, images usecase.ImageProcessor, clock usecase.Clock) (*Module, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	service := usecase.NewService(repo, decks, blobs, images, clock)
	return &Module{service: service, rest: rest.NewHandler(service, cfg)}, nil
}

func (m *Module) Routes(mux *http.ServeMux) {
	m.rest.Routes(mux)
}

func (m *Module) Get(ctx context.Context, userID, id uuid.UUID) (domain.Card, error) {
	return m.service.Get(ctx, userID, id)
}

func (m *Module) List(ctx context.Context, userID uuid.UUID, filter usecase.ListFilter) ([]domain.Card, error) {
	return m.service.List(ctx, userID, filter)
}

func (m *Module) Count(ctx context.Context, userID uuid.UUID) (int, error) {
	cards, err := m.service.List(ctx, userID, usecase.ListFilter{})
	if err != nil {
		return 0, err
	}
	return len(cards), nil
}

func (m *Module) DeckCard(ctx context.Context, deckID, cardID uuid.UUID) (domain.Card, error) {
	return m.service.DeckCard(ctx, deckID, cardID)
}

func (m *Module) ListDeck(ctx context.Context, deckID uuid.UUID) ([]domain.Card, error) {
	return m.service.ListDeck(ctx, deckID)
}

func (m *Module) CountByDecks(ctx context.Context, deckIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	return m.service.CountByDecks(ctx, deckIDs)
}

func (m *Module) OpenDeckImage(ctx context.Context, deckID, cardID uuid.UUID) (io.ReadCloser, domain.Image, error) {
	return m.service.OpenDeckImage(ctx, deckID, cardID)
}

func (m *Module) OpenImage(ctx context.Context, userID, cardID uuid.UUID) (io.ReadCloser, domain.Image, error) {
	return m.service.OpenImage(ctx, userID, cardID)
}

func (m *Module) CreateMany(ctx context.Context, userID, deckID uuid.UUID, items []usecase.NewCard) (int, error) {
	return m.service.CreateMany(ctx, userID, deckID, items)
}

func (m *Module) CopyDeck(ctx context.Context, fromDeckID, toUserID, toDeckID uuid.UUID) (int, error) {
	return m.service.CopyDeck(ctx, fromDeckID, toUserID, toDeckID)
}

func (m *Module) DeleteByDeck(ctx context.Context, userID, deckID uuid.UUID) error {
	return m.service.DeleteByDeck(ctx, userID, deckID)
}

func (m *Module) OnDelete(hook func(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID) error) {
	m.service.OnDelete(hook)
}
