package cards

import (
	"net/http"
	"time"

	"github.com/dev/anki/internal/cards/adapter/in/rest"
	"github.com/dev/anki/internal/cards/adapter/out/postgres"
	"github.com/dev/anki/internal/cards/config"
	"github.com/dev/anki/internal/cards/usecase"
)

type Module struct {
	rest *rest.Handler
}

func New(cfg config.Config, db postgres.Querier) (*Module, error) {
	return NewWith(cfg, postgres.NewRepository(db), time.Now)
}

func NewWith(cfg config.Config, repo usecase.Repository, clock usecase.Clock) (*Module, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	service := usecase.NewService(repo, clock)
	return &Module{rest: rest.NewHandler(service, cfg)}, nil
}

func (m *Module) Routes(mux *http.ServeMux) {
	m.rest.Routes(mux)
}
