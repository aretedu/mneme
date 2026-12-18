package review

import (
	"context"
	"net/http"
	"time"
	"uuid"

	"github.com/aretedu/mneme/internal/cards/review/adapter/in/rest"
	"github.com/aretedu/mneme/internal/cards/review/adapter/out/postgres"
	"github.com/aretedu/mneme/internal/cards/review/config"
	"github.com/aretedu/mneme/internal/cards/review/domain"
	"github.com/aretedu/mneme/internal/cards/review/usecase"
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
		NewPerDay:     cfg.NewCardsPerDay,
		RecallsPerDay: cfg.RecallsPerDay,
		RecallAfter:   time.Duration(cfg.RecallAfter) * 24 * time.Hour,
		Defaults:      cfg.Defaults(),
		Algorithm:     cfg.DefaultAlgorithm(),
	})

	return &Module{service: service, rest: rest.NewHandler(service, cfg)}, nil
}

func (m *Module) Routes(mux *http.ServeMux) {
	m.rest.Routes(mux)
}

func (m *Module) Log(ctx context.Context, userID uuid.UUID, before time.Time, limit int) ([]domain.LogEntry, error) {
	return m.service.Log(ctx, userID, before, limit)
}

func (m *Module) Summary(ctx context.Context, userID uuid.UUID) (usecase.Summary, error) {
	return m.service.Summary(ctx, userID)
}

func (m *Module) Progress(ctx context.Context, userID uuid.UUID, query usecase.StatsQuery) (usecase.Progress, error) {
	return m.service.Progress(ctx, userID, query)
}

func (m *Module) States(ctx context.Context, userID, deckID uuid.UUID) ([]domain.State, error) {
	return m.service.States(ctx, userID, &deckID)
}

func (m *Module) Algorithm(ctx context.Context, userID, deckID uuid.UUID) (string, error) {
	settings, err := m.service.Settings(ctx, userID, deckID)
	if err != nil {
		return "", err
	}

	return string(settings.Effective), nil
}

func (m *Module) CopySettings(ctx context.Context, userID, fromDeckID, toDeckID uuid.UUID) error {
	return m.service.CopySettings(ctx, userID, fromDeckID, toDeckID)
}

func (m *Module) ForgetDeck(ctx context.Context, userID, deckID uuid.UUID) error {
	return m.service.ForgetDeck(ctx, userID, deckID)
}

func (m *Module) Forget(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID) error {
	return m.service.Forget(ctx, userID, cardIDs)
}
