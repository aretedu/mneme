package identity

import (
	"context"
	"crypto/rand"
	"net/http"
	"time"
	"uuid"

	"github.com/aretedu/mneme/internal/users/identity/adapter/in/rest"
	"github.com/aretedu/mneme/internal/users/identity/adapter/out/oidc"
	"github.com/aretedu/mneme/internal/users/identity/adapter/out/postgres"
	"github.com/aretedu/mneme/internal/users/identity/config"
	"github.com/aretedu/mneme/internal/users/identity/usecase"
	"github.com/aretedu/mneme/kit/audit"
)

const providerName = "google"

type Module struct {
	service *usecase.Service
	rest    *rest.Handler
}

type Headers struct {
	User string
	Role string
}

func New(cfg config.Config, db postgres.Querier, accounts usecase.Accounts, headers Headers) (*Module, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	provider := oidc.New(oidc.Config{
		Name:         providerName,
		Issuer:       cfg.GoogleIssuer,
		ClientID:     cfg.GoogleClientID,
		ClientSecret: cfg.GoogleClientSecret,
		RedirectURL:  cfg.RedirectURL(),
	})

	return NewWith(cfg, postgres.NewRepository(db), provider, accounts, headers, time.Now, rand.Text), nil
}

func NewWith(
	cfg config.Config, repo usecase.Repository, provider usecase.Provider, accounts usecase.Accounts,
	headers Headers, clock usecase.Clock, secret usecase.Secrets,
) *Module {
	service := usecase.NewService(repo, provider, accounts, clock, secret, usecase.Settings{
		SessionTTL: cfg.SessionTTL,
		RenewAfter: cfg.SessionRenewAfter,
		LoginTTL:   cfg.LoginTTL,
	})
	handler := rest.NewHandler(service, rest.Options{
		Provider:     provider.Name(),
		PublicOrigin: cfg.PublicOrigin,
		CookieName:   cfg.CookieName,
		CookieSecure: cfg.CookieSecure,
		UserHeader:   headers.User,
		RoleHeader:   headers.Role,
	})

	return &Module{service: service, rest: handler}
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

func (m *Module) Forget(ctx context.Context, userID uuid.UUID) error {
	return m.service.Forget(ctx, userID)
}
