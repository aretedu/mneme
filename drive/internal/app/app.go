package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	billingv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/billing/v1"
	drivev1 "github.com/aretedu/mneme-contracts/gen/go/mneme/drive/v1"
	"github.com/aretedu/mneme-drive/internal/files"
	"github.com/aretedu/mneme-drive/internal/files/adapter/out/billing"
	"github.com/aretedu/mneme-drive/internal/files/adapter/out/objectstore"
	"github.com/aretedu/mneme-drive/internal/files/adapter/out/owners"
	"github.com/aretedu/mneme-kit/audit"
	"github.com/aretedu/mneme-kit/audit/auditgrpc"
	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/grpcx"
	kitstore "github.com/aretedu/mneme-kit/objectstore"
	"github.com/aretedu/mneme-kit/service"
)

const (
	bucketAttempts = 30
	bucketWait     = time.Second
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
		"grpc_addr", cfg.GRPC.Addr,
		"services", cfg.Owners.Services(),
		"billing_grpc", cfg.Billing.GRPCTarget,
		"default_quota_bytes", cfg.Files.DefaultQuotaBytes,
		"max_file_bytes", cfg.Files.MaxFileBytes,
	}
}

func build(ctx context.Context, cfg *Config, rt *service.Runtime) (service.App, error) {
	filesPool, err := rt.Postgres(ctx, "files", cfg.Files.DatabaseURL)
	if err != nil {
		return service.App{}, err
	}

	auditPool, err := rt.Postgres(ctx, "audit", cfg.Audit.DatabaseURL)
	if err != nil {
		return service.App{}, err
	}

	events := audit.NewStore(auditPool, "drive")

	store, err := kitstore.New(cfg.Storage)
	if err != nil {
		return service.App{}, fmt.Errorf("init object store: %w", err)
	}

	if err := store.EnsureBucket(ctx, bucketAttempts, bucketWait); err != nil {
		return service.App{}, err
	}

	slog.InfoContext(ctx, "object store ready", "endpoint", cfg.Storage.Endpoint, "bucket", cfg.Storage.Bucket)

	clients := make(map[string]drivev1.FileOwnerServiceClient, len(cfg.Owners.Targets))
	for owner, target := range cfg.Owners.Targets {
		conn, err := rt.Dial(owner, target)
		if err != nil {
			return service.App{}, err
		}

		clients[owner] = drivev1.NewFileOwnerServiceClient(conn)
	}

	billingConn, err := rt.Dial("billing", cfg.Billing.GRPCTarget)
	if err != nil {
		return service.App{}, err
	}

	plans := billing.NewPlans(billingv1.NewEntitlementServiceClient(billingConn), cfg.Billing.Timeout)

	filesModule, err := files.New(
		cfg.Files, cfg.Owners.Services(), filesPool, objectstore.NewFiles(store),
		owners.NewClients(clients, cfg.Owners.Timeout), plans,
	)
	if err != nil {
		return service.App{}, fmt.Errorf("init files module: %w", err)
	}

	filesModule.UseAudit(events)
	slog.InfoContext(ctx, "modules ready", "modules", []string{"files"})

	mux := http.NewServeMux()
	filesModule.Routes(mux)
	srv := grpcx.NewServer(grpc.ChainUnaryInterceptor(audit.UnaryActor), grpc.ChainStreamInterceptor(audit.StreamActor))
	filesModule.RegisterGRPC(srv)
	drivev1.RegisterAdminServiceServer(srv, adminServer{files: filesModule.Service()})
	auditgrpc.Register(srv, events)
	healthpb.RegisterHealthServer(srv, health.NewServer())

	return service.App{
		HTTP: Handler(*cfg, mux), GRPC: srv, GRPCConfig: cfg.GRPC,
		Workers: []func(context.Context) error{events.Janitor(cfg.Audit.Retention, cfg.Audit.PurgeEvery)},
	}, nil
}

func Handler(cfg Config, routes *http.ServeMux) http.Handler {
	return service.Handler(routes, auth.TrustedHeader(cfg.Auth.UserIDHeader))
}
