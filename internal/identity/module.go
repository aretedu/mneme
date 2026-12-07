package identity

import (
	"context"
	"crypto/rand"
	"net/http"
	"time"
	"uuid"

	"github.com/aretedu/mneme-users/internal/identity/adapter/in/rest"
	"github.com/aretedu/mneme-users/internal/identity/adapter/out/oidc"
	"github.com/aretedu/mneme-users/internal/identity/adapter/out/postgres"
	"github.com/aretedu/mneme-users/internal/identity/config"
	"github.com/aretedu/mneme-users/internal/identity/usecase"
)

const providerName = "google"

type Module struct {
	service *usecase.Service
	rest    *rest.Handler
}

func New(cfg config.Config, db postgres.Querier, accounts usecase.Accounts, userHeader string) (*Module, error) {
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

	return NewWith(cfg, postgres.NewRepository(db), provider, accounts, userHeader, time.Now, rand.Text), nil
}

func NewWith(
	cfg config.Config, repo usecase.Repository, provider usecase.Provider, accounts usecase.Accounts,
	userHeader string, clock usecase.Clock, secret usecase.Secrets,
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
		UserHeader:   userHeader,
	})

	return &Module{service: service, rest: handler}
}

func (m *Module) Routes(mux *http.ServeMux) {
	m.rest.Routes(mux)
}

func (m *Module) Forget(ctx context.Context, userID uuid.UUID) error {
	return m.service.Forget(ctx, userID)
}
