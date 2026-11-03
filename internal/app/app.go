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

	"github.com/dev/anki/internal/cards"
	"github.com/dev/anki/internal/platform/auth"
	"github.com/dev/anki/internal/platform/httpserver"
	"github.com/dev/anki/internal/platform/httpx"
	"github.com/dev/anki/internal/platform/logging"
	"github.com/dev/anki/internal/platform/postgres"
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
	slog.SetDefault(logging.New(os.Stdout, cfg.Log.Logging()))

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

	cardsPool, err := postgres.Connect(ctx, cfg.Cards.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect cards database: %w", err)
	}
	a.onClose(cardsPool.Close)

	cardsModule, err := cards.New(cfg.Cards, cardsPool)
	if err != nil {
		return nil, fmt.Errorf("init cards module: %w", err)
	}

	mux := http.NewServeMux()
	cardsModule.Routes(mux)
	a.handler = Handler(cfg, mux)
	return a, nil
}

func Handler(cfg Config, routes http.Handler) http.Handler {
	return httpx.Chain(routes,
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
