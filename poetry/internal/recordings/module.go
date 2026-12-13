package recordings

import (
	"context"
	"net/http"
	"time"
	"uuid"

	"github.com/aretedu/mneme-poetry/internal/recordings/adapter/in/rest"
	"github.com/aretedu/mneme-poetry/internal/recordings/adapter/out/postgres"
	"github.com/aretedu/mneme-poetry/internal/recordings/config"
	"github.com/aretedu/mneme-poetry/internal/recordings/usecase"
)

type Module struct {
	service *usecase.Service
	rest    *rest.Handler
}

func New(cfg config.Config, db postgres.Querier, poems usecase.Poems, files usecase.Files) (*Module, error) {
	return NewWith(cfg, postgres.NewRepository(db), poems, files, time.Now)
}

func NewWith(
	cfg config.Config, repo usecase.Repository, poems usecase.Poems, files usecase.Files, clock usecase.Clock,
) (*Module, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	service := usecase.NewService(repo, poems, files, clock)

	return &Module{service: service, rest: rest.NewHandler(service, cfg.MaxBytes)}, nil
}

func (m *Module) Routes(mux *http.ServeMux) {
	m.rest.Routes(mux)
}

func (m *Module) PoemDeleted(ctx context.Context, userID, poemID uuid.UUID) error {
	return m.service.PoemDeleted(ctx, userID, poemID)
}

func (m *Module) ReleaseFiles(ctx context.Context, userID uuid.UUID, fileIDs []uuid.UUID) (int, error) {
	return m.service.ReleaseFiles(ctx, userID, fileIDs)
}

func (m *Module) DeleteUserData(ctx context.Context, userID uuid.UUID) (int, error) {
	return m.service.DeleteUserData(ctx, userID)
}
