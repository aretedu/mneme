package accounts

import (
	"context"
	"time"
	"uuid"

	"github.com/aretedu/mneme/internal/users/accounts/adapter/in/rest"
	"github.com/aretedu/mneme/internal/users/accounts/adapter/out/postgres"
	"github.com/aretedu/mneme/internal/users/accounts/config"
	"github.com/aretedu/mneme/internal/users/accounts/domain"
	"github.com/aretedu/mneme/internal/users/accounts/usecase"
	"github.com/aretedu/mneme/kit/audit"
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

func (m *Module) Routes(mux rest.Router) {
	m.rest.Routes(mux)
}

func (m *Module) SignIn(ctx context.Context, profile domain.ExternalProfile) (domain.User, error) {
	return m.service.SignIn(ctx, profile)
}

func (m *Module) Get(ctx context.Context, id uuid.UUID) (domain.User, error) {
	return m.service.Get(ctx, id)
}

func (m *Module) UseAudit(recorder audit.Recorder) {
	m.service.UseAudit(recorder)
}

func (m *Module) Service() *usecase.Service {
	return m.service
}

func (m *Module) OnDelete(hook func(ctx context.Context, userID uuid.UUID) error) {
	m.service.OnDelete(hook)
}
