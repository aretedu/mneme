package usage

import (
	"context"
	"log/slog"
	"time"
	"uuid"

	"github.com/aretedu/mneme/internal/assistant/usage/adapter/in/rest"
	"github.com/aretedu/mneme/internal/assistant/usage/adapter/meter"
	"github.com/aretedu/mneme/internal/assistant/usage/adapter/out/postgres"
	"github.com/aretedu/mneme/internal/assistant/usage/config"
	"github.com/aretedu/mneme/internal/assistant/usage/usecase"
	"github.com/aretedu/mneme/kit/ai"
	"github.com/aretedu/mneme/kit/audit"
)

type Budget = usecase.Budget

type Module struct {
	service *usecase.Service
	rest    *rest.Handler
	keep    time.Duration
	calls   time.Duration
	every   time.Duration
}

func New(cfg config.Config, db postgres.Querier, budget Budget) (*Module, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	prices, err := cfg.PriceList()
	if err != nil {
		return nil, err
	}

	if budget == nil {
		fallback := cfg.DailyMicros
		budget = func(context.Context, uuid.UUID) int64 { return fallback }
	}

	service := usecase.NewService(postgres.NewRepository(db), prices, budget, cfg.TotalMicros, time.Now)

	return &Module{
		service: service, rest: rest.NewHandler(service), keep: cfg.Keep, calls: cfg.KeepCalls, every: cfg.CleanupEvery,
	}, nil
}

func (m *Module) Routes(mux rest.Router) {
	m.rest.Routes(mux)
}

func (m *Module) Begin(ctx context.Context, userID uuid.UUID) (context.Context, bool, error) {
	return m.service.Begin(ctx, userID)
}

func (m *Module) Classifier(next ai.Classifier, model string) ai.Classifier {
	return meter.Classifier(next, m.service, model)
}

func (m *Module) Agent(next ai.Agent, model string) ai.Agent {
	return meter.Agent(next, m.service, model)
}

func (m *Module) UseAudit(recorder audit.Recorder) {
	m.service.UseAudit(recorder)
}

func (m *Module) Service() *usecase.Service {
	return m.service
}

func (m *Module) DeleteUserData(ctx context.Context, userID uuid.UUID) (int, error) {
	return m.service.DeleteUserData(ctx, userID)
}

func (m *Module) Run(ctx context.Context) error {
	ticker := time.NewTicker(m.every)
	defer ticker.Stop()

	for {
		n, err := m.service.Cleanup(ctx, m.keep, m.calls)
		if err != nil && ctx.Err() == nil {
			slog.WarnContext(ctx, "ai usage cleanup failed", "err", err)
		} else if n > 0 {
			slog.InfoContext(ctx, "old ai usage deleted", "rows", n)
		}

		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}
