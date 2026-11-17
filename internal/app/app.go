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

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	audiov1 "github.com/aretedu/mneme-contracts/gen/go/mneme/audio/v1"
	cardsv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/cards/v1"
	drivev1 "github.com/aretedu/mneme-contracts/gen/go/mneme/drive/v1"
	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/grpcx"
	"github.com/aretedu/mneme-kit/httpserver"
	"github.com/aretedu/mneme-kit/httpx"
	"github.com/aretedu/mneme-kit/logging"
	"github.com/aretedu/mneme-kit/postgres"
	"github.com/aretedu/mneme-kit/telemetry"
	"github.com/aretedu/mneme-users/internal/accounts"
	"github.com/aretedu/mneme-users/internal/agents"
	"github.com/aretedu/mneme-users/internal/identity"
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
		"public_origin", cfg.Identity.PublicOrigin,
		"google_issuer", cfg.Identity.GoogleIssuer,
		"cards_grpc", cfg.Cards.GRPCTarget,
		"drive_grpc", cfg.Drive.GRPCTarget,
		"audio_grpc", cfg.Audio.GRPCTarget,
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

	accountsPool, err := a.connect(ctx, "accounts", cfg.Accounts.DatabaseURL)
	if err != nil {
		return nil, err
	}
	identityPool, err := a.connect(ctx, "identity", cfg.Identity.DatabaseURL)
	if err != nil {
		return nil, err
	}
	agentsPool, err := a.connect(ctx, "agents", cfg.Agents.DatabaseURL)
	if err != nil {
		return nil, err
	}

	cardsConn, err := grpcx.Dial(cfg.Cards.GRPCTarget)
	if err != nil {
		return nil, fmt.Errorf("connect cards: %w", err)
	}
	a.onClose(func() { _ = cardsConn.Close() })

	driveConn, err := grpcx.Dial(cfg.Drive.GRPCTarget)
	if err != nil {
		return nil, fmt.Errorf("connect drive: %w", err)
	}
	a.onClose(func() { _ = driveConn.Close() })

	audioConn, err := grpcx.Dial(cfg.Audio.GRPCTarget)
	if err != nil {
		return nil, fmt.Errorf("connect audio: %w", err)
	}
	a.onClose(func() { _ = audioConn.Close() })

	accountsModule, err := accounts.New(cfg.Accounts, accountsPool)
	if err != nil {
		return nil, fmt.Errorf("init accounts module: %w", err)
	}
	identityModule, err := identity.New(cfg.Identity, identityPool, identityAccounts{accounts: accountsModule}, cfg.Auth.UserIDHeader)
	if err != nil {
		return nil, fmt.Errorf("init identity module: %w", err)
	}
	accountsModule.OnDelete(cardsData{client: cardsv1.NewUserDataServiceClient(cardsConn), timeout: cfg.Cards.Timeout}.Delete)
	accountsModule.OnDelete(audioData{client: audiov1.NewUserDataServiceClient(audioConn), timeout: cfg.Audio.Timeout}.Delete)
	accountsModule.OnDelete(driveData{client: drivev1.NewUserDataServiceClient(driveConn), timeout: cfg.Drive.Timeout}.Delete)
	agentsModule, err := agents.New(cfg.Agents, agentsPool, cfg.Identity.PublicOrigin, cfg.Auth.UserIDHeader)
	if err != nil {
		return nil, fmt.Errorf("init agents module: %w", err)
	}
	accountsModule.OnDelete(identityModule.Forget)
	accountsModule.OnDelete(agentsModule.Forget)
	slog.InfoContext(ctx, "modules ready", "modules", []string{"accounts", "identity", "agents"})

	mux := http.NewServeMux()
	identityModule.Routes(mux)
	agentsModule.PublicRoutes(mux)
	accountsModule.Routes(protected{mux: mux, middleware: auth.TrustedHeader(cfg.Auth.UserIDHeader)})
	agentsModule.Routes(protected{mux: mux, middleware: auth.TrustedHeader(cfg.Auth.UserIDHeader)})
	a.handler = Handler(mux)

	a.grpc = grpcx.NewServer()
	accountsModule.RegisterGRPC(a.grpc)
	healthpb.RegisterHealthServer(a.grpc, health.NewServer())
	return a, nil
}

func Handler(routes *http.ServeMux) http.Handler {
	return httpx.Chain(httpx.Routes(routes),
		httpx.Trace,
		httpx.RequestID,
		httpx.AccessLog,
		httpx.Recover,
		httpx.SecureHeaders,
	)
}

type protected struct {
	mux        *http.ServeMux
	middleware httpx.Middleware
}

func (p protected) Handle(pattern string, handler http.Handler) {
	p.mux.Handle(pattern, p.middleware(handler))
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
