package journal

import (
	"context"
	"time"

	"github.com/aretedu/mneme-admin/internal/journal/adapter/out/postgres"
	"github.com/aretedu/mneme-admin/internal/journal/config"
	"github.com/aretedu/mneme-admin/internal/journal/usecase"
)

type Module struct {
	service *usecase.Service
	keep    time.Duration
	every   time.Duration
}

func New(cfg config.Config, db postgres.Querier) (*Module, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return &Module{
		service: usecase.NewService(postgres.NewRepository(db), time.Now),
		keep:    cfg.KeepViews,
		every:   cfg.CleanupEvery,
	}, nil
}

func (m *Module) Service() *usecase.Service {
	return m.service
}

func (m *Module) Run(ctx context.Context) error {
	return m.service.Janitor(m.keep, m.every)(ctx)
}
