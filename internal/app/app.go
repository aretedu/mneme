package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/aretedu/mneme-admin/internal/console"
	"github.com/aretedu/mneme-admin/internal/journal"
	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/service"
)

func Run(ctx context.Context) error {
	return service.Run(ctx, load, summary, build)
}

func load() (*Config, error) {
	cfg, err := LoadConfig(nil)
	if err != nil {
		return nil, err
	}

	return &cfg, nil
}

func summary(cfg *Config) []any {
	return []any{
		"users_grpc", cfg.Users.GRPCTarget,
		"cards_grpc", cfg.Cards.GRPCTarget,
		"drive_grpc", cfg.Drive.GRPCTarget,
		"billing_grpc", cfg.Billing.GRPCTarget,
		"assistant_grpc", cfg.Assistant.GRPCTarget,
	}
}

func build(ctx context.Context, cfg *Config, rt *service.Runtime) (service.App, error) {
	pool, err := rt.Postgres(ctx, "journal", cfg.Journal.DatabaseURL)
	if err != nil {
		return service.App{}, err
	}

	journalModule, err := journal.New(cfg.Journal, pool)
	if err != nil {
		return service.App{}, fmt.Errorf("init journal module: %w", err)
	}

	upstreams := console.Upstreams{}

	for _, u := range []struct {
		name   string
		client service.Client
		into   *console.Upstream
	}{
		{"users", cfg.Users, &upstreams.Users},
		{"cards", cfg.Cards, &upstreams.Cards},
		{"drive", cfg.Drive, &upstreams.Drive},
		{"billing", cfg.Billing, &upstreams.Billing},
		{"assistant", cfg.Assistant, &upstreams.Assistant},
	} {
		conn, err := rt.Dial(u.name, u.client.GRPCTarget)
		if err != nil {
			return service.App{}, err
		}

		*u.into = console.Upstream{Conn: conn, Timeout: u.client.Timeout}
	}

	consoleModule := console.New(upstreams, journalBridge{journal: journalModule.Service()})

	slog.InfoContext(ctx, "modules ready", "modules", []string{"console", "journal"})

	trustedUser, trustedRole := auth.TrustedHeader(cfg.Auth.UserIDHeader), auth.TrustedRole(cfg.Auth.RoleHeader)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	consoleModule.Routes(service.Router{Mux: mux, Middleware: func(next http.Handler) http.Handler {
		return trustedUser(trustedRole(next))
	}})

	return service.App{
		HTTP:    service.Handler(mux),
		Workers: []func(context.Context) error{journalModule.Run},
	}, nil
}
