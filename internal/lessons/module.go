package lessons

import (
	"context"
	"net/http"
	"time"
	"uuid"

	"github.com/aretedu/mneme-audio/internal/lessons/adapter/in/rest"
	"github.com/aretedu/mneme-audio/internal/lessons/adapter/out/postgres"
	"github.com/aretedu/mneme-audio/internal/lessons/config"
	"github.com/aretedu/mneme-audio/internal/lessons/usecase"
)

type Deps struct {
	Decks   usecase.Decks
	Speech  usecase.Speech
	Encoder usecase.Encoder
	Files   usecase.Files
}

type Module struct {
	service *usecase.Service
	rest    *rest.Handler
}

func New(cfg config.Config, db postgres.Querier, deps Deps) (*Module, error) {
	return NewWith(cfg, postgres.NewRepository(db), deps, time.Now)
}

func NewWith(cfg config.Config, repo usecase.Repository, deps Deps, clock usecase.Clock) (*Module, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	service := usecase.NewService(cfg, repo, deps.Decks, deps.Speech, deps.Encoder, deps.Files, clock)

	return &Module{service: service, rest: rest.NewHandler(service, cfg.MaxBodyBytes)}, nil
}

func (m *Module) Routes(mux *http.ServeMux) {
	m.rest.Routes(mux)
}

func (m *Module) Run(ctx context.Context) error {
	return m.service.Run(ctx)
}

func (m *Module) ReleaseFiles(ctx context.Context, ownerID uuid.UUID, fileIDs []uuid.UUID) (int, error) {
	return m.service.ReleaseFiles(ctx, ownerID, fileIDs)
}

func (m *Module) DeleteUserData(ctx context.Context, ownerID uuid.UUID) (int, error) {
	return m.service.DeleteUserData(ctx, ownerID)
}
