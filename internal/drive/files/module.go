package files

import (
	"context"
	"net/http"
	"time"
	"uuid"

	"github.com/aretedu/mneme/internal/drive/files/adapter/in/rest"
	"github.com/aretedu/mneme/internal/drive/files/adapter/out/postgres"
	"github.com/aretedu/mneme/internal/drive/files/config"
	"github.com/aretedu/mneme/internal/drive/files/usecase"
	"github.com/aretedu/mneme/kit/audit"
)

type Module struct {
	service *usecase.Service
	rest    *rest.Handler
}

func New(
	cfg config.Config, services []string, db postgres.Querier, store usecase.Store, owners usecase.Owners,
	plans usecase.Plans,
) (*Module, error) {
	return NewWith(cfg, services, postgres.NewRepository(db), store, owners, plans, time.Now)
}

func NewWith(
	cfg config.Config, services []string, repo usecase.Repository, store usecase.Store, owners usecase.Owners,
	plans usecase.Plans, clock usecase.Clock,
) (*Module, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	service := usecase.NewService(cfg, services, repo, store, owners, plans, clock)

	return &Module{service: service, rest: rest.NewHandler(service)}, nil
}

func (m *Module) Routes(mux *http.ServeMux) {
	m.rest.Routes(mux)
}

func (m *Module) UseAudit(recorder audit.Recorder) {
	m.service.UseAudit(recorder)
}

func (m *Module) Service() *usecase.Service {
	return m.service
}

func (m *Module) DeleteUserData(ctx context.Context, ownerID uuid.UUID) (usecase.Deleted, error) {
	return m.service.DeleteUserData(ctx, ownerID)
}
