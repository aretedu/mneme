package admin

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aretedu/mneme/internal/admin/console"
	"github.com/aretedu/mneme/internal/admin/journal"
	journalconfig "github.com/aretedu/mneme/internal/admin/journal/config"
	"github.com/aretedu/mneme/internal/admin/visits"
	visitsconfig "github.com/aretedu/mneme/internal/admin/visits/config"
	"github.com/aretedu/mneme/kit/httpx"
	"github.com/aretedu/mneme/kit/service"
)

type Config struct {
	Journal journalconfig.Config `envPrefix:"JOURNAL_"`
	Visits  visitsconfig.Config  `envPrefix:"VISITS_"`
}

func (c Config) Validate() error {
	return errors.Join(c.Journal.Validate(), c.Visits.Validate())
}

type Sources = console.Sources

type Deps struct {
	Sources      Sources
	Names        visits.Names
	PublicOrigin string
}

type Group struct {
	journal *journal.Module
	console *console.Module
	visits  *visits.Module
}

func New(cfg Config, db *pgxpool.Pool, deps Deps) (*Group, error) {
	journalModule, err := journal.New(cfg.Journal, db)
	if err != nil {
		return nil, fmt.Errorf("init journal module: %w", err)
	}

	consoleModule := console.New(deps.Sources, journalBridge{journal: journalModule.Service()})

	visitsModule, err := visits.New(cfg.Visits, db, deps.Names, deps.PublicOrigin)
	if err != nil {
		return nil, fmt.Errorf("init visits module: %w", err)
	}

	return &Group{journal: journalModule, console: consoleModule, visits: visitsModule}, nil
}

func (g *Group) Handler(signedIn, maybeSignedIn httpx.Middleware) http.Handler {
	mux := http.NewServeMux()
	admin := service.Router{Mux: mux, Middleware: signedIn}
	g.console.Routes(admin)
	g.visits.AdminRoutes(admin)
	g.visits.PublicRoutes(service.Router{Mux: mux, Middleware: maybeSignedIn})

	return httpx.Routes(mux)
}

func (g *Group) DeleteUserData(ctx context.Context, userID uuid.UUID) error {
	if err := g.visits.Service().DeleteUser(ctx, userID); err != nil {
		return fmt.Errorf("delete user visits: %w", err)
	}

	return nil
}

func (g *Group) Workers() []func(context.Context) error {
	return []func(context.Context) error{g.journal.Run, g.visits.Run}
}
