package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	drivev1 "github.com/aretedu/mneme-contracts/gen/go/mneme/drive/v1"
	"github.com/aretedu/mneme-drive/internal/files"
	"github.com/aretedu/mneme-drive/internal/files/adapter/out/objectstore"
	"github.com/aretedu/mneme-drive/internal/files/adapter/out/owners"
	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/grpcx"
	"github.com/aretedu/mneme-kit/httpserver"
	"github.com/aretedu/mneme-kit/httpx"
	"github.com/aretedu/mneme-kit/logging"
	"github.com/aretedu/mneme-kit/postgres"
	"github.com/aretedu/mneme-kit/telemetry"
)

const (
	bucketAttempts = 30
	bucketWait     = time.Second
)

type App struct {
	cfg     Config
	handler http.Handler
	grpc    *grpc.Server
	closers []func()
}

func Run(ctx context.Context) error {
	slog.SetDefault(logging.New(os.Stdout, logging.Config{}))

	cfg, err := LoadConfig(nil)
	if err != nil {
		return err
	}
	tel, err := telemetry.Setup(ctx, cfg.Telemetry)
	if err != nil {
		return fmt.Errorf("set up telemetry: %w", err)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cfg.HTTP.ShutdownTimeout)
		defer cancel()
		if err := tel.Shutdown(shutdownCtx); err != nil {
			slog.Error("telemetry shutdown failed", "err", err)
		}
	}()

	slog.SetDefault(logging.New(os.Stdout, cfg.Log.Logging(), tel.LogHandler()))
	slog.Info("config loaded",
		"log_level", cfg.Log.Level.String(),
		"http_addr", cfg.HTTP.Addr,
		"grpc_addr", cfg.GRPC.Addr,
		"services", cfg.Owners.Services(),
		"default_quota_bytes", cfg.Files.DefaultQuotaBytes,
		"max_file_bytes", cfg.Files.MaxFileBytes,
	)

	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	context.AfterFunc(ctx, stop)

	a, err := New(ctx, cfg)
	if err != nil {
		return err
	}

	err = a.Serve(ctx)
	a.Close()
	if err != nil {
		return err
	}
	slog.Info("app stopped")
	return nil
}

func New(ctx context.Context, cfg Config) (_ *App, err error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	a := &App{cfg: cfg}
	defer func() {
		if err != nil {
			a.Close()
		}
	}()

	filesPool, err := a.connect(ctx, "files", cfg.Files.DatabaseURL)
	if err != nil {
		return nil, err
	}

	store, err := objectstore.New(cfg.Storage)
	if err != nil {
		return nil, fmt.Errorf("init object store: %w", err)
	}
	if err := store.EnsureBucket(ctx, bucketAttempts, bucketWait); err != nil {
		return nil, err
	}
	slog.InfoContext(ctx, "object store ready", "endpoint", cfg.Storage.Endpoint, "bucket", cfg.Storage.Bucket)

	clients := make(map[string]drivev1.FileOwnerServiceClient, len(cfg.Owners.Targets))
	for service, target := range cfg.Owners.Targets {
		conn, err := grpcx.Dial(target)
		if err != nil {
			return nil, fmt.Errorf("connect %s: %w", service, err)
		}
		a.onClose(func() { _ = conn.Close() })
		clients[service] = drivev1.NewFileOwnerServiceClient(conn)
	}

	filesModule, err := files.New(cfg.Files, cfg.Owners.Services(), filesPool, objectstore.NewFiles(store), owners.NewClients(clients, cfg.Owners.Timeout))
	if err != nil {
		return nil, fmt.Errorf("init files module: %w", err)
	}
	slog.InfoContext(ctx, "modules ready", "modules", []string{"files"})

	mux := http.NewServeMux()
	filesModule.Routes(mux)
	a.handler = Handler(cfg, mux)

	a.grpc = grpcx.NewServer()
	filesModule.RegisterGRPC(a.grpc)
	healthpb.RegisterHealthServer(a.grpc, health.NewServer())
	return a, nil
}

func Handler(cfg Config, routes *http.ServeMux) http.Handler {
	return httpx.Chain(httpx.Routes(routes),
		httpx.Trace,
		httpx.RequestID,
		httpx.AccessLog,
		httpx.Recover,
		httpx.SecureHeaders,
		auth.TrustedHeader(cfg.Auth.UserIDHeader),
	)
}

func (a *App) connect(ctx context.Context, module, databaseURL string) (*pgxpool.Pool, error) {
	pool, err := postgres.Connect(ctx, databaseURL, module)
	if err != nil {
		return nil, fmt.Errorf("connect %s database: %w", module, err)
	}
	a.onClose(pool.Close)

	conn := pool.Config().ConnConfig
	slog.InfoContext(ctx, "database connected", "module", module, "host", conn.Host, "port", conn.Port, "database", conn.Database)
	return pool, nil
}

func (a *App) Serve(ctx context.Context) error {
	group, ctx := errgroup.WithContext(ctx)
	group.Go(func() error { return httpserver.Run(ctx, a.cfg.HTTP.Server(), a.handler) })
	group.Go(func() error { return grpcx.Run(ctx, a.cfg.GRPC, a.grpc) })
	return group.Wait()
}

func (a *App) Close() {
	for _, v := range slices.Backward(a.closers) {
		v()
	}
	a.closers = nil
}

func (a *App) onClose(fn func()) {
	a.closers = append(a.closers, fn)
}
