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
	"github.com/dev/anki/internal/decks"
	"github.com/dev/anki/internal/platform/auth"
	"github.com/dev/anki/internal/platform/httpserver"
	"github.com/dev/anki/internal/platform/httpx"
	"github.com/dev/anki/internal/platform/logging"
	"github.com/dev/anki/internal/platform/postgres"
	"github.com/dev/anki/internal/review"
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

	decksPool, err := postgres.Connect(ctx, cfg.Decks.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect decks database: %w", err)
	}
	a.onClose(decksPool.Close)

	cardsPool, err := postgres.Connect(ctx, cfg.Cards.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect cards database: %w", err)
	}
	a.onClose(cardsPool.Close)

	reviewPool, err := postgres.Connect(ctx, cfg.Review.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect review database: %w", err)
	}
	a.onClose(reviewPool.Close)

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

	mux := http.NewServeMux()
	decksModule.Routes(mux)
	cardsModule.Routes(mux)
	reviewModule.Routes(mux)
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
