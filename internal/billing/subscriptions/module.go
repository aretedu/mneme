package subscriptions

import (
	"context"
	"fmt"
	"net/http"
	"time"
	"uuid"

	"github.com/aretedu/mneme/internal/billing/subscriptions/adapter/in/rest"
	"github.com/aretedu/mneme/internal/billing/subscriptions/adapter/out/fakepay"
	"github.com/aretedu/mneme/internal/billing/subscriptions/adapter/out/nopay"
	"github.com/aretedu/mneme/internal/billing/subscriptions/adapter/out/postgres"
	"github.com/aretedu/mneme/internal/billing/subscriptions/config"
	"github.com/aretedu/mneme/internal/billing/subscriptions/domain"
	"github.com/aretedu/mneme/internal/billing/subscriptions/usecase"
	"github.com/aretedu/mneme/kit/audit"
)

type Module struct {
	service   *usecase.Service
	rest      *rest.Handler
	simulator *fakepay.Simulator
}

func New(cfg config.Config, db postgres.Querier) (*Module, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	repo := postgres.NewRepository(db)

	if cfg.Provider == nopay.Name {
		return NewWith(cfg, repo, nopay.Provider{}, time.Now)
	}

	provider, err := fakepay.New(cfg.FakeSecret)
	if err != nil {
		return nil, err
	}

	m, err := NewWith(cfg, repo, provider, time.Now)
	if err != nil {
		return nil, err
	}

	m.simulator = fakepay.NewSimulator(provider, m.service)

	return m, nil
}

func NewWith(
	cfg config.Config, repo usecase.Repository, provider usecase.Provider, clock usecase.Clock,
) (*Module, error) {
	catalog, err := cfg.Catalog()
	if err != nil {
		return nil, fmt.Errorf("subscriptions config: %w", err)
	}

	service := usecase.NewService(usecase.Settings{
		Catalog:       catalog,
		Calendar:      domain.Calendar{Month: cfg.MonthLength},
		RetryDelays:   cfg.RetryDelays,
		CheckoutTTL:   cfg.CheckoutTTL,
		ReturnURL:     cfg.ReturnURL,
		PendingAfter:  cfg.PendingAfter,
		RenewalBatch:  cfg.RenewalBatch,
		RenewalPeriod: cfg.RenewalInterval,
	}, repo, provider, clock)

	return &Module{service: service, rest: rest.NewHandler(service)}, nil
}

func (m *Module) Routes(signedIn rest.Router) {
	m.rest.Routes(signedIn)

	if m.simulator != nil {
		m.simulator.Routes(signedIn)
	}
}

func (m *Module) PublicRoutes(mux *http.ServeMux) {
	m.rest.PublicRoutes(mux)
}

func (m *Module) UseAudit(recorder audit.Recorder) {
	m.service.UseAudit(recorder)
}

func (m *Module) Service() *usecase.Service {
	return m.service
}

func (m *Module) Run(ctx context.Context) error {
	return m.service.Run(ctx)
}

func (m *Module) DeleteUserData(ctx context.Context, userID uuid.UUID) (int64, error) {
	return m.service.DeleteUserData(ctx, userID)
}
