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

	cardsv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/cards/v1"
	drivev1 "github.com/aretedu/mneme-contracts/gen/go/mneme/drive/v1"
	usersv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/users/v1"

	"github.com/aretedu/mneme-cards/internal/cards"
	"github.com/aretedu/mneme-cards/internal/cards/adapter/out/drive"
	"github.com/aretedu/mneme-cards/internal/cards/adapter/out/processor"
	"github.com/aretedu/mneme-cards/internal/decks"
	"github.com/aretedu/mneme-cards/internal/plugins"
	"github.com/aretedu/mneme-cards/internal/registry"
	"github.com/aretedu/mneme-cards/internal/review"
	"github.com/aretedu/mneme-cards/internal/transfer"
	"github.com/aretedu/mneme-cards/internal/transfer/format"
	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/fetch"
	"github.com/aretedu/mneme-kit/grpcx"
	"github.com/aretedu/mneme-kit/httpserver"
	"github.com/aretedu/mneme-kit/httpx"
	"github.com/aretedu/mneme-kit/images"
	"github.com/aretedu/mneme-kit/logging"
	"github.com/aretedu/mneme-kit/postgres"
	"github.com/aretedu/mneme-kit/telemetry"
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
		"user_id_header", cfg.Auth.UserIDHeader,
		"drive_grpc", cfg.Drive.GRPCTarget,
		"traces", cfg.Telemetry.TracesEndpoint != "",
		"metrics", cfg.Telemetry.MetricsEndpoint != "",
		"otlp_logs", cfg.Telemetry.LogsEndpoint != "",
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

	decksPool, err := a.connect(ctx, "decks", cfg.Decks.DatabaseURL)
	if err != nil {
		return nil, err
	}

	cardsPool, err := a.connect(ctx, "cards", cfg.Cards.DatabaseURL)
	if err != nil {
		return nil, err
	}

	reviewPool, err := a.connect(ctx, "review", cfg.Review.DatabaseURL)
	if err != nil {
		return nil, err
	}

	driveConn, err := grpcx.Dial(cfg.Drive.GRPCTarget)
	if err != nil {
		return nil, fmt.Errorf("connect drive: %w", err)
	}
	a.onClose(func() { _ = driveConn.Close() })
	files := drive.NewFiles(drivev1.NewFileServiceClient(driveConn), cfg.Drive.Timeout)
	imageLimits := images.DefaultLimits()
	imageLimits.MaxBytes = cfg.Cards.MaxImageBytes

	pluginsPool, err := a.connect(ctx, "plugins", cfg.Plugins.DatabaseURL)
	if err != nil {
		return nil, err
	}
	pluginsModule, err := plugins.New(pluginsPool)
	if err != nil {
		return nil, fmt.Errorf("init plugins module: %w", err)
	}

	decksModule, err := decks.New(cfg.Decks, decksPool)
	if err != nil {
		return nil, fmt.Errorf("init decks module: %w", err)
	}
	imageProcessor := processor.NewProcessor(imageLimits)
	cardsModule, err := cards.New(cfg.Cards, cardsPool, decksModule, files, imageProcessor, pluginsModule)
	if err != nil {
		return nil, fmt.Errorf("init cards module: %w", err)
	}
	reviewModule, err := review.New(cfg.Review, reviewPool, reviewCards{cards: cardsModule})
	if err != nil {
		return nil, fmt.Errorf("init review module: %w", err)
	}
	usersConn, err := grpcx.Dial(cfg.Users.GRPCTarget)
	if err != nil {
		return nil, fmt.Errorf("connect users: %w", err)
	}
	a.onClose(func() { _ = usersConn.Close() })
	registryModule := registry.New(
		registryDecks{decks: decksModule},
		registryCards{cards: cardsModule},
		registryAuthors{client: usersv1.NewUserServiceClient(usersConn), timeout: cfg.Users.Timeout},
		registryPlugins{plugins: pluginsModule},
	)

	transferLimits := format.DefaultLimits()
	transferLimits.MaxImageBytes = cfg.Cards.MaxImageBytes
	transferModule := transfer.New(
		transferDecks{decks: decksModule},
		transferCards{cards: cardsModule},
		transferImages{processor: imageProcessor, files: files, fetcher: fetch.New(fetchOptions(cfg.Cards.MaxImageBytes))},
		transferLimits,
	)

	decksModule.OnDelete(cardsModule.DeleteByDeck)
	cardsModule.OnDelete(reviewModule.Forget)

	slog.InfoContext(ctx, "modules ready", "modules", []string{"plugins", "decks", "cards", "review", "registry", "transfer"})

	mux := http.NewServeMux()
	pluginsModule.Routes(mux)
	decksModule.Routes(mux)
	cardsModule.Routes(mux)
	reviewModule.Routes(mux)
	registryModule.Routes(mux)
	transferModule.Routes(mux)
	a.handler = Handler(cfg, mux)

	a.grpc = grpcx.NewServer()
	cardsv1.RegisterUserDataServiceServer(a.grpc, userData{decks: decksModule, cards: cardsModule, plugins: pluginsModule})
	cardsModule.RegisterGRPC(a.grpc)
	cardsv1.RegisterDeckContentServiceServer(a.grpc, deckContent{decks: decksModule, cards: cardsModule})
	cardsv1.RegisterAgentServiceServer(a.grpc, agentServer{decks: decksModule, cards: cardsModule, transfer: transferModule})
	healthpb.RegisterHealthServer(a.grpc, health.NewServer())
	return a, nil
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

func fetchOptions(maxBytes int64) fetch.Options {
	opts := fetch.DefaultOptions()
	opts.MaxBytes = maxBytes
	opts.UserAgent = "mneme-cards/1"
	return opts
}
