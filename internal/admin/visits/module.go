package visits

import (
	"context"
	"time"

	"github.com/aretedu/mneme/internal/admin/visits/adapter/in/rest"
	"github.com/aretedu/mneme/internal/admin/visits/adapter/out/postgres"
	"github.com/aretedu/mneme/internal/admin/visits/config"
	"github.com/aretedu/mneme/internal/admin/visits/usecase"
)

type Names = usecase.Names

type Module struct {
	service *usecase.Service
	rest    *rest.Handler
	keep    time.Duration
	every   time.Duration
}

func New(cfg config.Config, db postgres.Querier, names Names, publicOrigin string) (*Module, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	service := usecase.NewService(postgres.NewRepository(db), names, publicOrigin, time.Now)

	return &Module{
		service: service,
		rest: rest.NewHandler(service, rest.Options{
			CookieName: cfg.CookieName, CookieMaxAge: cfg.CookieMaxAge, CookieSecure: cfg.CookieSecure,
			ClientIPHeader: cfg.ClientIPHeader, CountryHeader: cfg.CountryHeader, RateLimit: cfg.RateLimit,
			RateWindow: cfg.RateWindow,
		}, time.Now),
		keep:  cfg.Keep,
		every: cfg.CleanupEvery,
	}, nil
}

func (m *Module) Service() *usecase.Service {
	return m.service
}

func (m *Module) PublicRoutes(mux rest.Router) {
	m.rest.PublicRoutes(mux)
}

func (m *Module) AdminRoutes(mux rest.Router) {
	m.rest.AdminRoutes(mux)
}

func (m *Module) Run(ctx context.Context) error {
	return m.service.Janitor(m.keep, m.every)(ctx)
}
