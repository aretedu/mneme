package transfer

import (
	"context"
	"net/http"
	"time"
	"uuid"

	"github.com/aretedu/mneme/internal/cards/transfer/adapter/in/rest"
	"github.com/aretedu/mneme/internal/cards/transfer/format"
	"github.com/aretedu/mneme/internal/cards/transfer/usecase"
)

const (
	concurrentImports = 2
	importQueueWait   = 5 * time.Second
)

type Module struct {
	service *usecase.Service
	rest    *rest.Handler
}

func New(
	decks usecase.Decks, cards usecase.Cards, images usecase.Images, review usecase.ReviewSettings,
	limits format.Limits,
) *Module {
	service := usecase.NewService(decks, cards, images, review, limits, concurrentImports, importQueueWait)
	return &Module{service: service, rest: rest.NewHandler(service, limits)}
}

func (m *Module) Import(
	ctx context.Context, userID uuid.UUID, raw []byte, opts usecase.ImportOptions,
) (usecase.Imported, error) {
	return m.service.Import(ctx, userID, raw, opts)
}

func (m *Module) Split(ctx context.Context, userID, deckID uuid.UUID, size int) ([]usecase.Deck, error) {
	return m.service.Split(ctx, userID, deckID, size)
}

func (m *Module) Document(ctx context.Context, userID, deckID uuid.UUID) (usecase.Document, error) {
	return m.service.Document(ctx, userID, deckID)
}

func (m *Module) PlanDocument(
	ctx context.Context, userID, deckID uuid.UUID, raw []byte, version string,
) (usecase.Plan, error) {
	return m.service.PlanDocument(ctx, userID, deckID, raw, version)
}

func (m *Module) ApplyDocument(
	ctx context.Context, userID, deckID uuid.UUID, raw []byte, version string,
) (usecase.Plan, usecase.Document, error) {
	return m.service.ApplyDocument(ctx, userID, deckID, raw, version)
}

func (m *Module) Routes(mux *http.ServeMux) {
	m.rest.Routes(mux)
}
