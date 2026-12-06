package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	"github.com/aretedu/mneme-ai/claude"
	"github.com/aretedu/mneme-ai/gemini"
	"github.com/aretedu/mneme-ai/jev"
	"github.com/aretedu/mneme-assistant/internal/concierge"
	"github.com/aretedu/mneme-assistant/internal/deckops"
	"github.com/aretedu/mneme-assistant/internal/deckops/cards"
	"github.com/aretedu/mneme-assistant/internal/editor"
	"github.com/aretedu/mneme-assistant/internal/skill"
	"github.com/aretedu/mneme-assistant/internal/tools"
	"github.com/aretedu/mneme-assistant/internal/usage"
	assistantv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/assistant/v1"
	billingv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/billing/v1"
	cardsv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/cards/v1"
	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/grpcx"
	"github.com/aretedu/mneme-kit/service"
)

const (
	version         = "1.0.0"
	maxMCPBodyBytes = 4 << 20
	instructions    = "mneme is a spaced repetition flashcard app. Use these tools to read and change the user's decks. Before writing cards call get_deck_format once. Ask the user before deleting cards or decks. Decks locked against AI can only be read."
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
		"cards_grpc", cfg.Cards.GRPCTarget,
		"public_origin", cfg.PublicOrigin,
		"editor_claude_model", cfg.Editor.ClaudeModel,
		"editor_enabled", cfg.Concierge.JevAPIKey != "" && (cfg.Editor.AnthropicAPIKey != "" || cfg.Editor.GeminiAPIKey != ""),
		"grpc_addr", cfg.GRPC.Addr,
		"concierge_classifier", cfg.Concierge.JevAPIKey != "",
		"concierge_actions", cfg.Concierge.AnthropicAPIKey != "",
		"concierge_claude_model", cfg.Concierge.ClaudeModel,
		"concierge_webhook", cfg.Concierge.WebhookURL != "",
	}
}

func build(ctx context.Context, cfg *Config, rt *service.Runtime) (service.App, error) {
	skillModule, err := skill.New(cfg.PublicOrigin)
	if err != nil {
		return service.App{}, fmt.Errorf("init skill module: %w", err)
	}
	cardsConn, err := rt.Dial("cards", cfg.Cards.GRPCTarget)
	if err != nil {
		return service.App{}, err
	}

	billingConn, err := rt.Dial("billing", cfg.Billing.GRPCTarget)
	if err != nil {
		return service.App{}, err
	}
	limits := plans{client: billingv1.NewEntitlementServiceClient(billingConn), timeout: cfg.Billing.Timeout, fallback: cfg.Usage.DailyMicros}
	usagePool, err := rt.Postgres(ctx, "usage", cfg.Usage.DatabaseURL)
	if err != nil {
		return service.App{}, err
	}
	usageModule, err := usage.New(cfg.Usage, usagePool, limits.aiDailyMicros)
	if err != nil {
		return service.App{}, fmt.Errorf("init usage module: %w", err)
	}

	cardsClient := cards.New(cardsv1.NewAgentServiceClient(cardsConn), cfg.Cards.Timeout)
	toolsModule := tools.New(cardsClient, tools.Options{
		Version:      version,
		UserHeader:   cfg.Auth.UserIDHeader,
		ScopeHeader:  cfg.Agent.ScopeHeader,
		Instructions: instructions,
		Skill:        skillModule.Markdown(),
		Schema:       skillModule.Schema(),
		MaxBodyBytes: maxMCPBodyBytes,
	})

	var model editor.Model
	var provider string
	switch {
	case cfg.Editor.AnthropicAPIKey != "":
		provider = "claude"
		model = editor.FromGenerator(usageModule.Generator(claude.New(claude.Config{
			APIKey:  cfg.Editor.AnthropicAPIKey,
			Model:   cfg.Editor.ClaudeModel,
			Effort:  cfg.Editor.ClaudeEffort,
			Timeout: cfg.Editor.Timeout,
			Retries: 1,
		}), cfg.Editor.ClaudeModel), cfg.Editor.MaxOutputTokens)
	case cfg.Editor.GeminiAPIKey != "":
		provider = "gemini"
		model = editor.FromGenerator(usageModule.Generator(gemini.New(gemini.Config{
			Endpoint: cfg.Editor.GeminiEndpoint,
			APIKey:   cfg.Editor.GeminiAPIKey,
			Model:    cfg.Editor.GeminiModel,
			Timeout:  cfg.Editor.Timeout,
		}), cfg.Editor.GeminiModel), cfg.Editor.MaxOutputTokens)
	}
	if cfg.Concierge.JevAPIKey == "" {
		model = nil
		slog.WarnContext(ctx, "editor assistant disabled: no jev api key")
	} else if model == nil {
		slog.WarnContext(ctx, "editor assistant disabled: no anthropic or gemini api key")
	}
	editorService := editor.NewService(model, skillModule.Markdown(), editor.Limits{
		PerMinute:      cfg.Editor.PerMinute,
		MaxDocument:    cfg.Editor.MaxDocumentBytes,
		MaxMessages:    30,
		MaxMessageText: 4000,
	}, usageModule, time.Now).WithProvider(provider)
	if cfg.Concierge.JevAPIKey != "" {
		editorService.WithGuard(editor.NewJevGuard(usageModule.Classifier(jev.New(jev.Config{
			Endpoint: cfg.Concierge.JevEndpoint,
			APIKey:   cfg.Concierge.JevAPIKey,
			Model:    cfg.Concierge.JevModel,
			Timeout:  cfg.Concierge.JevTimeout,
		}), cfg.Concierge.JevModel)), editor.DefaultThresholds)
	}
	conciergePool, err := rt.Postgres(ctx, "concierge", cfg.Concierge.DatabaseURL)
	if err != nil {
		return service.App{}, err
	}
	conciergeModule, err := concierge.New(cfg.Concierge, conciergePool, deckops.New(cardsClient), skillModule.Markdown(), cfg.PublicOrigin, usageModule, usageModule)
	if err != nil {
		return service.App{}, fmt.Errorf("init concierge module: %w", err)
	}
	if cfg.Concierge.JevAPIKey == "" {
		slog.WarnContext(ctx, "concierge disabled: no jev api key")
	}
	if cfg.Concierge.AnthropicAPIKey == "" {
		slog.WarnContext(ctx, "concierge actions disabled: no anthropic api key")
	}
	slog.InfoContext(ctx, "modules ready", "modules", []string{"skill", "tools", "editor", "concierge", "usage"})

	signedIn := service.Router{Mux: http.NewServeMux(), Middleware: auth.TrustedHeader(cfg.Auth.UserIDHeader)}
	mux := signedIn.Mux
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	skillModule.Routes(mux)
	toolsModule.Routes(signedIn)
	editor.NewHandler(editorService, int64(cfg.Editor.MaxDocumentBytes)+64<<10).Routes(signedIn)
	conciergeModule.Routes(signedIn)
	usageModule.Routes(signedIn)

	srv := grpcx.NewServer()
	assistantv1.RegisterUserDataServiceServer(srv, userData{concierge: conciergeModule, usage: usageModule})
	healthpb.RegisterHealthServer(srv, health.NewServer())
	return service.App{
		HTTP:       service.Handler(mux),
		GRPC:       srv,
		GRPCConfig: cfg.GRPC,
		Workers:    []func(context.Context) error{conciergeModule.Run, usageModule.Run},
	}, nil
}
