package admin

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aretedu/mneme/internal/admin/console"
	"github.com/aretedu/mneme/internal/admin/journal"
	journalconfig "github.com/aretedu/mneme/internal/admin/journal/config"
	"github.com/aretedu/mneme/kit/httpx"
	"github.com/aretedu/mneme/kit/service"
)

type Config struct {
	Journal journalconfig.Config `envPrefix:"JOURNAL_"`
}

func (c Config) Validate() error {
	return c.Journal.Validate()
}

type Sources = console.Sources

type Group struct {
	journal *journal.Module
	console *console.Module
}

func New(cfg Config, db *pgxpool.Pool, sources Sources) (*Group, error) {
	journalModule, err := journal.New(cfg.Journal, db)
	if err != nil {
		return nil, fmt.Errorf("init journal module: %w", err)
	}

	consoleModule := console.New(sources, journalBridge{journal: journalModule.Service()})

	return &Group{journal: journalModule, console: consoleModule}, nil
}

func (g *Group) Handler(signedIn httpx.Middleware) http.Handler {
	mux := http.NewServeMux()
	g.console.Routes(service.Router{Mux: mux, Middleware: signedIn})

	return httpx.Routes(mux)
}

func (g *Group) Workers() []func(context.Context) error {
	return []func(context.Context) error{g.journal.Run}
}
