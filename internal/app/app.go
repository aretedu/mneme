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

	"github.com/dev/mneme/internal/cards"
	"github.com/dev/mneme/internal/decks"
	"github.com/dev/mneme/internal/platform/auth"
	"github.com/dev/mneme/internal/platform/httpserver"
	"github.com/dev/mneme/internal/platform/httpx"
	"github.com/dev/mneme/internal/platform/logging"
	"github.com/dev/mneme/internal/platform/postgres"
	"github.com/dev/mneme/internal/platform/telemetry"
	"github.com/dev/mneme/internal/review"
)

type App struct {
	cfg     Config
	handler http.Handler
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

	decksModule, err := decks.New(cfg.Decks, decksPool)
	if err != nil {
		return nil, fmt.Errorf("init decks module: %w", err)
	}
	cardsModule, err := cards.New(cfg.Cards, cardsPool, decksModule)
	if err != nil {
		return nil, fmt.Errorf("init cards module: %w", err)
	}
	reviewModule, err := review.New(cfg.Review, reviewPool, reviewCards{cards: cardsModule})
	if err != nil {
		return nil, fmt.Errorf("init review module: %w", err)
	}
	decksModule.OnDelete(cardsModule.DeleteByDeck)
	cardsModule.OnDelete(reviewModule.Forget)

	slog.InfoContext(ctx, "modules ready", "modules", []string{"decks", "cards", "review"})

	mux := http.NewServeMux()
	decksModule.Routes(mux)
	cardsModule.Routes(mux)
	reviewModule.Routes(mux)
	a.handler = Handler(cfg, mux)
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
	return httpserver.Run(ctx, a.cfg.HTTP.Server(), a.handler)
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
