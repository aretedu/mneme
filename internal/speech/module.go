package speech

import (
	"context"
	"net/http"
	"time"
	"uuid"

	"github.com/aretedu/mneme-audio/internal/speech/adapter/in/rest"
	"github.com/aretedu/mneme-audio/internal/speech/adapter/out/postgres"
	"github.com/aretedu/mneme-audio/internal/speech/config"
	"github.com/aretedu/mneme-audio/internal/speech/domain"
	"github.com/aretedu/mneme-audio/internal/speech/usecase"
)

type Deps struct {
	Voices     []domain.Voice
	Engine     usecase.Engine
	Phonemizer usecase.Phonemizer
	Encoder    usecase.Encoder
	Files      usecase.Files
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
	service := usecase.NewService(cfg, deps.Voices, deps.Engine, deps.Phonemizer, deps.Encoder, deps.Files, repo, clock)
	return &Module{service: service, rest: rest.NewHandler(service, service.DefaultVoice, cfg.MaxBodyBytes)}, nil
}

func (m *Module) Routes(mux *http.ServeMux) {
	m.rest.Routes(mux)
}

func (m *Module) Speak(ctx context.Context, ownerID uuid.UUID, req usecase.SpeechRequest) (usecase.Speech, error) {
	return m.service.Speak(ctx, ownerID, req)
}

func (m *Module) Render(ctx context.Context, ownerID uuid.UUID, req usecase.SpeechRequest) (usecase.Audio, error) {
	return m.service.Render(ctx, ownerID, req)
}

func (m *Module) DefaultVoice(language string) string {
	return m.service.DefaultVoice(language)
}

func (m *Module) ReleaseFiles(ctx context.Context, ownerID uuid.UUID, fileIDs []uuid.UUID) (int, error) {
	return m.service.ReleaseFiles(ctx, ownerID, fileIDs)
}

func (m *Module) DeleteUserData(ctx context.Context, ownerID uuid.UUID) (int, int, error) {
	return m.service.DeleteUserData(ctx, ownerID)
}
