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

	"github.com/aretedu/mneme-assistant/internal/editor"
	"github.com/aretedu/mneme-assistant/internal/editor/gemini"
	"github.com/aretedu/mneme-assistant/internal/skill"
	"github.com/aretedu/mneme-assistant/internal/tools"
	"github.com/aretedu/mneme-assistant/internal/tools/cards"
	cardsv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/cards/v1"
	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/grpcx"
	"github.com/aretedu/mneme-kit/httpserver"
	"github.com/aretedu/mneme-kit/httpx"
	"github.com/aretedu/mneme-kit/logging"
	"github.com/aretedu/mneme-kit/telemetry"
)

const (
	version         = "1.0.0"
	maxMCPBodyBytes = 4 << 20
	instructions    = "mneme is a spaced repetition flashcard app. Use these tools to read and change the user's decks. Before writing cards call get_deck_format once. Ask the user before deleting cards or decks. Decks locked against AI can only be read."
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
		"cards_grpc", cfg.Cards.GRPCTarget,
		"public_origin", cfg.PublicOrigin,
		"gemini_model", cfg.Editor.GeminiModel,
		"editor_enabled", cfg.Editor.GeminiAPIKey != "",
	)

	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	context.AfterFunc(ctx, stop)

	a, err := New(ctx, cfg)
	if err != nil {
		return err
	}
	err = httpserver.Run(ctx, cfg.HTTP.Server(), a.handler)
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

	skillModule, err := skill.New(cfg.PublicOrigin)
	if err != nil {
		return nil, fmt.Errorf("init skill module: %w", err)
	}
	cardsConn, err := grpcx.Dial(cfg.Cards.GRPCTarget)
	if err != nil {
		return nil, fmt.Errorf("connect cards: %w", err)
	}
	a.onClose(func() { _ = cardsConn.Close() })

	toolsModule := tools.New(cards.New(cardsv1.NewAgentServiceClient(cardsConn), cfg.Cards.Timeout), tools.Options{
		Version:      version,
		UserHeader:   cfg.Auth.UserIDHeader,
		ScopeHeader:  cfg.Auth.ScopeHeader,
		Instructions: instructions,
		Skill:        skillModule.Markdown(),
		Schema:       skillModule.Schema(),
		MaxBodyBytes: maxMCPBodyBytes,
	})

	var model editor.Model
	if cfg.Editor.GeminiAPIKey != "" {
		model = gemini.New(gemini.Config{
			Endpoint:        cfg.Editor.GeminiEndpoint,
			APIKey:          cfg.Editor.GeminiAPIKey,
			Model:           cfg.Editor.GeminiModel,
			Timeout:         cfg.Editor.Timeout,
			MaxOutputTokens: cfg.Editor.MaxOutputTokens,
		})
	} else {
		slog.WarnContext(ctx, "editor assistant disabled: no gemini api key")
	}
	editorService := editor.NewService(model, skillModule.Markdown(), editor.Limits{
		Daily:          cfg.Editor.DailyLimit,
		PerMinute:      cfg.Editor.PerMinute,
		MaxDocument:    cfg.Editor.MaxDocumentBytes,
		MaxMessages:    30,
		MaxMessageText: 4000,
	}, time.Now)
	slog.InfoContext(ctx, "modules ready", "modules", []string{"skill", "tools", "editor"})

	signedIn := auth.TrustedHeader(cfg.Auth.UserIDHeader)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	skillModule.Routes(mux)
	toolsModule.Routes(protected{mux: mux, middleware: signedIn})
	editor.NewHandler(editorService, int64(cfg.Editor.MaxDocumentBytes)+64<<10).Routes(protected{mux: mux, middleware: signedIn})
	a.handler = httpx.Chain(httpx.Routes(mux),
		httpx.Trace,
		httpx.RequestID,
		httpx.AccessLog,
		httpx.Recover,
		httpx.SecureHeaders,
	)
	return a, nil
}

type protected struct {
	mux        *http.ServeMux
	middleware httpx.Middleware
}

func (p protected) Handle(pattern string, handler http.Handler) {
	p.mux.Handle(pattern, p.middleware(handler))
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
