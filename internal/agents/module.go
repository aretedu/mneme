package agents

import (
	"context"
	"crypto/rand"
	"net/http"
	"strings"
	"time"
	"uuid"

	"github.com/aretedu/mneme-kit/audit"
	"github.com/aretedu/mneme-users/internal/agents/adapter/in/rest"
	"github.com/aretedu/mneme-users/internal/agents/adapter/out/postgres"
	"github.com/aretedu/mneme-users/internal/agents/config"
	"github.com/aretedu/mneme-users/internal/agents/usecase"
)

const maxBodyBytes = 16 << 10

type Module struct {
	service *usecase.Service
	oauth   *rest.OAuthHandler
	rest    *rest.Handler
}

func New(cfg config.Config, db postgres.Querier, publicOrigin, userHeader string) (*Module, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return NewWith(cfg, postgres.NewRepository(db), publicOrigin, userHeader, time.Now, rand.Text), nil
}

func NewWith(
	cfg config.Config, repo usecase.Repository, publicOrigin, userHeader string,
	clock usecase.Clock, secret usecase.Secrets,
) *Module {
	issuer := strings.TrimRight(publicOrigin, "/")
	service := usecase.NewService(repo, clock, secret, usecase.Settings{
		Issuer:          issuer,
		Resource:        issuer + "/mcp",
		RequestTTL:      cfg.RequestTTL,
		CodeTTL:         cfg.CodeTTL,
		AccessTTL:       cfg.AccessTTL,
		RefreshTTL:      cfg.RefreshTTL,
		TouchEvery:      cfg.TouchEvery,
		StaleClientsTTL: cfg.StaleClientsTTL,
		MaxPersonal:     cfg.MaxPersonal,
	})
	oauth := rest.NewOAuthHandler(service, rest.Options{
		Issuer:      issuer,
		Resource:    issuer + "/mcp",
		UserHeader:  userHeader,
		ScopeHeader: cfg.ScopeHeader,
		TokenHeader: cfg.TokenHeader,
		MaxBody:     maxBodyBytes,
	}, rest.NewLimiter(cfg.RateLimit, cfg.RateWindow, clock))

	return &Module{service: service, oauth: oauth, rest: rest.NewHandler(service, maxBodyBytes)}
}

func (m *Module) PublicRoutes(mux *http.ServeMux) {
	m.oauth.Routes(mux)
}

func (m *Module) Routes(mux rest.Router) {
	m.rest.Routes(mux)
}

func (m *Module) UseAudit(recorder audit.Recorder) {
	m.service.UseAudit(recorder)
}

func (m *Module) Service() *usecase.Service {
	return m.service
}

func (m *Module) Forget(ctx context.Context, userID uuid.UUID) error {
	return m.service.Forget(ctx, userID)
}
