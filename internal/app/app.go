package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	"github.com/aretedu/mneme-ai/gemini"
	"github.com/aretedu/mneme-assistant/internal/concierge"
	"github.com/aretedu/mneme-assistant/internal/deckops"
	"github.com/aretedu/mneme-assistant/internal/deckops/cards"
	"github.com/aretedu/mneme-assistant/internal/editor"
	"github.com/aretedu/mneme-assistant/internal/skill"
	"github.com/aretedu/mneme-assistant/internal/tools"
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
		"gemini_model", cfg.Editor.GeminiModel,
		"editor_enabled", cfg.Editor.GeminiAPIKey != "",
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
	limits := plans{client: billingv1.NewEntitlementServiceClient(billingConn), timeout: cfg.Billing.Timeout}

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
	if cfg.Editor.GeminiAPIKey != "" {
		model = editor.FromGenerator(gemini.New(gemini.Config{
			Endpoint: cfg.Editor.GeminiEndpoint,
			APIKey:   cfg.Editor.GeminiAPIKey,
			Model:    cfg.Editor.GeminiModel,
			Timeout:  cfg.Editor.Timeout,
		}), cfg.Editor.MaxOutputTokens)
	} else {
		slog.WarnContext(ctx, "editor assistant disabled: no gemini api key")
	}
	editorService := editor.NewService(model, skillModule.Markdown(), editor.Limits{
		Daily:          cfg.Editor.DailyLimit,
		PerMinute:      cfg.Editor.PerMinute,
		MaxDocument:    cfg.Editor.MaxDocumentBytes,
		MaxMessages:    30,
		MaxMessageText: 4000,
	}, limits.allowance(editorDaily, cfg.Editor.DailyLimit), time.Now)
	conciergePool, err := rt.Postgres(ctx, "concierge", cfg.Concierge.DatabaseURL)
	if err != nil {
		return service.App{}, err
	}
	conciergeModule, err := concierge.New(cfg.Concierge, conciergePool, deckops.New(cardsClient), skillModule.Markdown(), cfg.PublicOrigin, limits.allowance(chatDaily, cfg.Concierge.DailyLimit))
	if err != nil {
		return service.App{}, fmt.Errorf("init concierge module: %w", err)
	}
	if cfg.Concierge.JevAPIKey == "" {
		slog.WarnContext(ctx, "concierge disabled: no jev api key")
	}
	if cfg.Concierge.AnthropicAPIKey == "" {
		slog.WarnContext(ctx, "concierge actions disabled: no anthropic api key")
	}
	slog.InfoContext(ctx, "modules ready", "modules", []string{"skill", "tools", "editor", "concierge"})

	signedIn := service.Router{Mux: http.NewServeMux(), Middleware: auth.TrustedHeader(cfg.Auth.UserIDHeader)}
	mux := signedIn.Mux
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	skillModule.Routes(mux)
	toolsModule.Routes(signedIn)
	editor.NewHandler(editorService, int64(cfg.Editor.MaxDocumentBytes)+64<<10).Routes(signedIn)
	conciergeModule.Routes(signedIn)

	srv := grpcx.NewServer()
	assistantv1.RegisterUserDataServiceServer(srv, userData{concierge: conciergeModule})
	healthpb.RegisterHealthServer(srv, health.NewServer())
	return service.App{
		HTTP:       service.Handler(mux),
		GRPC:       srv,
		GRPCConfig: cfg.GRPC,
		Workers:    []func(context.Context) error{conciergeModule.Run},
	}, nil
}
