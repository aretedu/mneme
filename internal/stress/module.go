package stress

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/aretedu/mneme-poetry/internal/stress/adapter/in/rest"
	"github.com/aretedu/mneme-poetry/internal/stress/adapter/out/postgres"
	"github.com/aretedu/mneme-poetry/internal/stress/config"
	"github.com/aretedu/mneme-poetry/internal/stress/usecase"
)

type Module struct {
	cfg     config.Config
	service *usecase.Service
	rest    *rest.Handler
}

func New(cfg config.Config, db postgres.DB) (*Module, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	service := usecase.NewService(postgres.NewRepository(db), time.Now)

	return &Module{cfg: cfg, service: service, rest: rest.NewHandler(service, cfg.MaxBodyBytes)}, nil
}

func (m *Module) Routes(mux *http.ServeMux) {
	m.rest.Routes(mux)
}

func (m *Module) Apply(ctx context.Context, language, text string) (string, error) {
	return m.service.Apply(ctx, language, text)
}

func (m *Module) Run(ctx context.Context) error {
	if err := m.service.Load(ctx, m.cfg.DictionaryPath); err != nil && ctx.Err() == nil {
		slog.ErrorContext(ctx, "stress dictionary was not loaded", "err", err)
	}

	<-ctx.Done()

	return nil
}
