package poems

import (
	"context"
	"net/http"
	"time"
	"uuid"

	"github.com/aretedu/mneme-poetry/internal/poems/adapter/in/rest"
	"github.com/aretedu/mneme-poetry/internal/poems/adapter/out/postgres"
	"github.com/aretedu/mneme-poetry/internal/poems/config"
	"github.com/aretedu/mneme-poetry/internal/poems/domain"
	"github.com/aretedu/mneme-poetry/internal/poems/usecase"
)

type Module struct {
	service *usecase.Service
	rest    *rest.Handler
}

func New(cfg config.Config, db postgres.Querier, stresser usecase.Stresser) (*Module, error) {
	return NewWith(cfg, postgres.NewRepository(db), stresser, time.Now)
}

func NewWith(
	cfg config.Config, repo usecase.Repository, stresser usecase.Stresser, clock usecase.Clock,
) (*Module, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	service := usecase.NewService(repo, stresser, clock)

	return &Module{service: service, rest: rest.NewHandler(service, cfg.MaxBodyBytes)}, nil
}

func (m *Module) Routes(mux *http.ServeMux) {
	m.rest.Routes(mux)
}

func (m *Module) OnChange(hook usecase.ChangeHook) {
	m.service.OnChange(hook)
}

func (m *Module) OnDelete(hook usecase.DeleteHook) {
	m.service.OnDelete(hook)
}

func (m *Module) Get(ctx context.Context, userID, id uuid.UUID) (domain.Poem, error) {
	return m.service.Get(ctx, userID, id)
}

func (m *Module) DeleteUserData(ctx context.Context, userID uuid.UUID) (int, int, error) {
	return m.service.DeleteUserData(ctx, userID)
}
