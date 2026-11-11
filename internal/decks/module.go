package decks

import (
	"context"
	"net/http"
	"time"
	"uuid"

	"github.com/aretedu/mneme-cards/internal/decks/adapter/in/rest"
	"github.com/aretedu/mneme-cards/internal/decks/adapter/out/postgres"
	"github.com/aretedu/mneme-cards/internal/decks/config"
	"github.com/aretedu/mneme-cards/internal/decks/usecase"
)

type Module struct {
	service *usecase.Service
	rest    *rest.Handler
}

func New(cfg config.Config, db postgres.Querier) (*Module, error) {
	return NewWith(cfg, postgres.NewRepository(db), time.Now)
}

func NewWith(cfg config.Config, repo usecase.Repository, clock usecase.Clock) (*Module, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	service := usecase.NewService(repo, clock)
	return &Module{service: service, rest: rest.NewHandler(service, cfg)}, nil
}

func (m *Module) Routes(mux *http.ServeMux) {
	m.rest.Routes(mux)
}

func (m *Module) Exists(ctx context.Context, userID, deckID uuid.UUID) (bool, error) {
	return m.service.Exists(ctx, userID, deckID)
}

func (m *Module) DeleteAllForUser(ctx context.Context, userID uuid.UUID) (int, error) {
	decks, err := m.service.List(ctx, userID)
	if err != nil {
		return 0, err
	}
	for _, deck := range decks {
		if err := m.service.Delete(ctx, userID, deck.ID); err != nil {
			return 0, err
		}
	}
	return len(decks), nil
}

func (m *Module) OnDelete(hook func(ctx context.Context, userID, deckID uuid.UUID) error) {
	m.service.OnDelete(hook)
}
