package associations

import (
	"context"
	"net/http"
	"time"
	"uuid"

	"github.com/aretedu/mneme-poetry/internal/associations/adapter/in/rest"
	"github.com/aretedu/mneme-poetry/internal/associations/adapter/out/postgres"
	"github.com/aretedu/mneme-poetry/internal/associations/config"
	"github.com/aretedu/mneme-poetry/internal/associations/domain"
	"github.com/aretedu/mneme-poetry/internal/associations/usecase"
	"github.com/aretedu/mneme-poetry/internal/verse"
)

type Module struct {
	service *usecase.Service
	rest    *rest.Handler
}

func New(cfg config.Config, db postgres.Querier, poems usecase.Poems) (*Module, error) {
	return NewWith(cfg, postgres.NewRepository(db), poems, time.Now)
}

func NewWith(cfg config.Config, repo usecase.Repository, poems usecase.Poems, clock usecase.Clock) (*Module, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	service := usecase.NewService(repo, poems, clock)

	return &Module{service: service, rest: rest.NewHandler(service, cfg.MaxBodyBytes)}, nil
}

func (m *Module) Routes(mux *http.ServeMux) {
	m.rest.Routes(mux)
}

func (m *Module) Attached(ctx context.Context, userID, poemID uuid.UUID) ([]domain.Association, error) {
	return m.service.Attached(ctx, userID, poemID)
}

func (m *Module) PoemChanged(ctx context.Context, userID, poemID uuid.UUID, after verse.Poem) error {
	return m.service.PoemChanged(ctx, userID, poemID, after)
}

func (m *Module) PoemDeleted(ctx context.Context, userID, poemID uuid.UUID) error {
	return m.service.PoemDeleted(ctx, userID, poemID)
}

func (m *Module) DeleteUserData(ctx context.Context, userID uuid.UUID) (int, error) {
	return m.service.DeleteUserData(ctx, userID)
}
