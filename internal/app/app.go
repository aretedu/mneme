package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	"github.com/aretedu/mneme-billing/internal/subscriptions"
	billingv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/billing/v1"
	"github.com/aretedu/mneme-kit/audit"
	"github.com/aretedu/mneme-kit/audit/auditgrpc"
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

	auditPool, err := rt.Postgres(ctx, "audit", cfg.Audit.DatabaseURL)
	if err != nil {
		return service.App{}, err
	}

	events := audit.NewStore(auditPool, "billing")

	module, err := subscriptions.New(cfg.Subscriptions, pool)
	if err != nil {
		return service.App{}, fmt.Errorf("init subscriptions module: %w", err)
	}

	module.UseAudit(events)

	slog.InfoContext(ctx, "modules ready", "modules", []string{"subscriptions"})

	mux := http.NewServeMux()
	module.PublicRoutes(mux)
	module.Routes(service.Router{Mux: mux, Middleware: auth.TrustedHeader(cfg.Auth.UserIDHeader)})

	srv := grpcx.NewServer(grpc.ChainUnaryInterceptor(audit.UnaryActor))
	module.RegisterGRPC(srv)
	billingv1.RegisterAdminServiceServer(srv, adminServer{billing: module.Service()})
	auditgrpc.Register(srv, events)
	healthpb.RegisterHealthServer(srv, health.NewServer())

	return service.App{
		HTTP: service.Handler(mux), GRPC: srv, GRPCConfig: cfg.GRPC,
		Workers: []func(context.Context) error{
			module.Run, events.Janitor(cfg.Audit.Retention, cfg.Audit.PurgeEvery),
		},
	}, nil
}
