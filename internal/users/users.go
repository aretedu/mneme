package users

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aretedu/mneme/internal/users/accounts"
	accountsconfig "github.com/aretedu/mneme/internal/users/accounts/config"
	accountsdomain "github.com/aretedu/mneme/internal/users/accounts/domain"
	accountsusecase "github.com/aretedu/mneme/internal/users/accounts/usecase"
	"github.com/aretedu/mneme/internal/users/agents"
	agentsconfig "github.com/aretedu/mneme/internal/users/agents/config"
	agentsusecase "github.com/aretedu/mneme/internal/users/agents/usecase"
	"github.com/aretedu/mneme/internal/users/identity"
	identityconfig "github.com/aretedu/mneme/internal/users/identity/config"
	identityusecase "github.com/aretedu/mneme/internal/users/identity/usecase"
	"github.com/aretedu/mneme/kit/audit"
	"github.com/aretedu/mneme/kit/httpx"
	"github.com/aretedu/mneme/kit/service"
)

var ErrUsage = errors.New("usage: mneme admin grant|revoke <email|user id>")

type Config struct {
	Accounts accountsconfig.Config `envPrefix:"ACCOUNTS_"`
	Identity identityconfig.Config `envPrefix:"IDENTITY_"`
	Agents   agentsconfig.Config   `envPrefix:"AGENTS_"`
}

func (c Config) Validate() error {
	return errors.Join(c.Accounts.Validate(), c.Identity.Validate(), c.Agents.Validate())
}

type UserData interface {
	DeleteUserData(ctx context.Context, userID uuid.UUID) error
}

type Group struct {
	accounts *accounts.Module
	identity *identity.Module
	agents   *agents.Module
}

func New(cfg Config, db *pgxpool.Pool, events *audit.Store, headers service.Auth, others UserData) (*Group, error) {
	accountsModule, err := accounts.New(cfg.Accounts, db)
	if err != nil {
		return nil, fmt.Errorf("init accounts module: %w", err)
	}

	identityModule, err := identity.New(
		cfg.Identity, db, identityAccounts{accounts: accountsModule},
		identity.Headers{User: headers.UserIDHeader, Role: headers.RoleHeader},
	)
	if err != nil {
		return nil, fmt.Errorf("init identity module: %w", err)
	}

	agentsModule, err := agents.New(cfg.Agents, db, cfg.Identity.PublicOrigin, headers.UserIDHeader)
	if err != nil {
		return nil, fmt.Errorf("init agents module: %w", err)
	}

	accountsModule.OnDelete(others.DeleteUserData)
	accountsModule.OnDelete(identityModule.Forget)
	accountsModule.OnDelete(agentsModule.Forget)
	accountsModule.OnDelete(func(ctx context.Context, userID uuid.UUID) error {
		_, err := events.DeleteUser(ctx, userID)
		return err
	})

	accountsModule.UseAudit(events)
	identityModule.UseAudit(events)
	agentsModule.UseAudit(events)

	return &Group{accounts: accountsModule, identity: identityModule, agents: agentsModule}, nil
}

func (g *Group) Handler(signedIn httpx.Middleware) http.Handler {
	mux := http.NewServeMux()
	g.identity.Routes(mux)
	g.agents.PublicRoutes(mux)

	router := service.Router{Mux: mux, Middleware: signedIn}
	g.accounts.Routes(router)
	g.agents.Routes(router)

	return httpx.Routes(mux)
}

func (g *Group) Accounts() *accountsusecase.Service {
	return g.accounts.Service()
}

func (g *Group) Sessions() *identityusecase.Service {
	return g.identity.Service()
}

func (g *Group) Agents() *agentsusecase.Service {
	return g.agents.Service()
}

func GrantRole(
	ctx context.Context, cfg accountsconfig.Config, db *pgxpool.Pool, events *audit.Store, args []string, out io.Writer,
) error {
	if len(args) != 2 {
		return ErrUsage
	}

	roles := map[string]accountsdomain.Role{"grant": accountsdomain.RoleAdmin, "revoke": accountsdomain.RoleUser}

	role := roles[args[0]]
	if role == "" {
		return ErrUsage
	}

	module, err := accounts.New(cfg, db)
	if err != nil {
		return err
	}

	module.UseAudit(events)

	user, err := module.Service().Resolve(ctx, args[1])
	if err != nil {
		return err
	}

	if err := module.Service().SetRole(ctx, user.ID, role); err != nil {
		return err
	}

	_, err = fmt.Fprintf(out, "%s (%s) is now %s\n", user.DisplayName, user.ID, role)

	return err
}
