package cards

import (
	"context"
	"io"
	"net/http"
	"time"
	"uuid"

	"google.golang.org/grpc"

	grpcadapter "github.com/aretedu/mneme-cards/internal/cards/adapter/in/grpc"
	"github.com/aretedu/mneme-cards/internal/cards/adapter/in/rest"
	"github.com/aretedu/mneme-cards/internal/cards/adapter/out/postgres"
	"github.com/aretedu/mneme-cards/internal/cards/config"
	"github.com/aretedu/mneme-cards/internal/cards/domain"
	"github.com/aretedu/mneme-cards/internal/cards/usecase"
	"github.com/aretedu/mneme-cards/internal/content"
	drivev1 "github.com/aretedu/mneme-contracts/gen/go/mneme/drive/v1"
)

type Module struct {
	service *usecase.Service
	rest    *rest.Handler
	plugins content.Plugins
}

func New(cfg config.Config, db postgres.Querier, decks usecase.Decks, files usecase.Files, images usecase.ImageProcessor, plugins content.Plugins) (*Module, error) {
	return NewWith(cfg, postgres.NewRepository(db), decks, files, images, time.Now, plugins)
}

func NewWith(cfg config.Config, repo usecase.Repository, decks usecase.Decks, files usecase.Files, images usecase.ImageProcessor, clock usecase.Clock, plugins content.Plugins) (*Module, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	service := usecase.NewService(repo, decks, files, images, clock, plugins)
	m := &Module{plugins: plugins}
	m.service, m.rest = service, rest.NewHandler(service, cfg)
	return m, nil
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

func (m *Module) ApplyDeck(ctx context.Context, userID, deckID uuid.UUID, changes usecase.DeckChanges) error {
	return m.service.ApplyDeck(ctx, userID, deckID, changes)
}

func (m *Module) CopyDeck(ctx context.Context, fromDeckID, toUserID, toDeckID uuid.UUID) (int, error) {
	return m.service.CopyDeck(ctx, fromDeckID, toUserID, toDeckID)
}

func (m *Module) DeleteByDeck(ctx context.Context, userID, deckID uuid.UUID) error {
	return m.service.DeleteByDeck(ctx, userID, deckID)
}

func (m *Module) ReleaseFiles(ctx context.Context, userID uuid.UUID, fileIDs []uuid.UUID) (int, error) {
	return m.service.ReleaseFiles(ctx, userID, fileIDs)
}

func (m *Module) RegisterGRPC(srv grpc.ServiceRegistrar) {
	drivev1.RegisterFileOwnerServiceServer(srv, grpcadapter.NewFileOwner(m.service))
}

type SpokenSide struct {
	Text     string
	Voice    string
	Language string
}

func (m *Module) Spoken(card domain.Card) (SpokenSide, SpokenSide) {
	front, frontVoice := content.Spoken(card.Front, m.plugins)
	back, backVoice := content.Spoken(card.Back, m.plugins)
	return SpokenSide{Text: front, Voice: frontVoice}, SpokenSide{Text: back, Voice: backVoice}
}

func (m *Module) OnDelete(hook func(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID) error) {
	m.service.OnDelete(hook)
}
