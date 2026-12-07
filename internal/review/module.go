package review

import (
	"context"
	"net/http"
	"time"
	"uuid"

	"github.com/aretedu/mneme-cards/internal/review/adapter/in/rest"
	"github.com/aretedu/mneme-cards/internal/review/adapter/out/postgres"
	"github.com/aretedu/mneme-cards/internal/review/config"
	"github.com/aretedu/mneme-cards/internal/review/usecase"
)

type Module struct {
	service *usecase.Service
	rest    *rest.Handler
}

func New(cfg config.Config, db postgres.Querier, cards usecase.Cards) (*Module, error) {
	return NewWith(cfg, postgres.NewRepository(db), cards, time.Now)
}

func NewWith(cfg config.Config, repo usecase.Repository, cards usecase.Cards, clock usecase.Clock) (*Module, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	service := usecase.NewService(repo, cards, clock, usecase.Options{
		NewPerDay: cfg.NewCardsPerDay,
		Defaults:  cfg.Defaults(),
		Algorithm: cfg.DefaultAlgorithm(),
	})

	return &Module{service: service, rest: rest.NewHandler(service, cfg)}, nil
}

func (m *Module) Routes(mux *http.ServeMux) {
	m.rest.Routes(mux)
}

func (m *Module) ForgetDeck(ctx context.Context, userID, deckID uuid.UUID) error {
	return m.service.ForgetDeck(ctx, userID, deckID)
}

func (m *Module) Forget(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID) error {
	return m.service.Forget(ctx, userID, cardIDs)
}
