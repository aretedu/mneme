package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	"github.com/aretedu/mneme-billing/internal/subscriptions"
	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/grpcx"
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
	s := cfg.Subscriptions

	return []any{
		"grpc_addr", cfg.GRPC.Addr,
		"provider", s.Provider,
		"currency", s.Currency,
		"month_length", s.MonthLength,
		"renewal_interval", s.RenewalInterval,
	}
}

func build(ctx context.Context, cfg *Config, rt *service.Runtime) (service.App, error) {
	pool, err := rt.Postgres(ctx, "subscriptions", cfg.Subscriptions.DatabaseURL)
	if err != nil {
		return service.App{}, err
	}

	module, err := subscriptions.New(cfg.Subscriptions, pool)
	if err != nil {
		return service.App{}, fmt.Errorf("init subscriptions module: %w", err)
	}

	slog.InfoContext(ctx, "modules ready", "modules", []string{"subscriptions"})

	mux := http.NewServeMux()
	module.PublicRoutes(mux)
	module.Routes(service.Router{Mux: mux, Middleware: auth.TrustedHeader(cfg.Auth.UserIDHeader)})

	srv := grpcx.NewServer()
	module.RegisterGRPC(srv)
	healthpb.RegisterHealthServer(srv, health.NewServer())

	return service.App{
		HTTP: service.Handler(mux), GRPC: srv, GRPCConfig: cfg.GRPC,
		Workers: []func(context.Context) error{module.Run},
	}, nil
}
