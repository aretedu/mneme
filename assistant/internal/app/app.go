package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	"github.com/aretedu/mneme-assistant/internal/concierge"
	"github.com/aretedu/mneme-assistant/internal/deckops"
	"github.com/aretedu/mneme-assistant/internal/deckops/cards"
	"github.com/aretedu/mneme-assistant/internal/skill"
	"github.com/aretedu/mneme-assistant/internal/tools"
	"github.com/aretedu/mneme-assistant/internal/usage"
	assistantv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/assistant/v1"
	billingv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/billing/v1"
	cardsv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/cards/v1"
	"github.com/aretedu/mneme-kit/audit"
	"github.com/aretedu/mneme-kit/audit/auditgrpc"
	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/grpcx"
	"github.com/aretedu/mneme-kit/service"
)

const (
	version         = "1.0.0"
	maxMCPBodyBytes = 4 << 20
	instructions    = "mneme is a spaced repetition flashcard app. Use these tools to read and change the user's " +
		"decks. Before writing cards call get_deck_format once. Ask the user before deleting cards or decks. Decks " +
		"locked against AI can only be read."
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

	limits := plans{
		client: billingv1.NewEntitlementServiceClient(billingConn), timeout: cfg.Billing.Timeout,
		fallback: cfg.Usage.DailyMicros,
	}

	auditPool, err := rt.Postgres(ctx, "audit", cfg.Audit.DatabaseURL)
	if err != nil {
		return service.App{}, err
	}

	events := audit.NewStore(auditPool, "assistant")

	usagePool, err := rt.Postgres(ctx, "usage", cfg.Usage.DatabaseURL)
	if err != nil {
		return service.App{}, err
	}

	usageModule, err := usage.New(cfg.Usage, usagePool, limits.aiDailyMicros)
	if err != nil {
		return service.App{}, fmt.Errorf("init usage module: %w", err)
	}

	usageModule.UseAudit(events)

	cardsClient := cards.New(cardsv1.NewAgentServiceClient(cardsConn), cfg.Cards.Timeout)
	toolsModule := tools.New(cardsClient, tools.Options{
		Version:      version,
		UserHeader:   cfg.Auth.UserIDHeader,
		ScopeHeader:  cfg.Agent.ScopeHeader,
		TokenHeader:  cfg.Agent.TokenHeader,
		Audit:        events,
		Instructions: instructions,
		Skill:        skillModule.Markdown(),
		Schema:       skillModule.Schema(),
		MaxBodyBytes: maxMCPBodyBytes,
	})

	conciergePool, err := rt.Postgres(ctx, "concierge", cfg.Concierge.DatabaseURL)
	if err != nil {
		return service.App{}, err
	}

	conciergeModule, err := concierge.New(cfg.Concierge, conciergePool, deckops.New(cardsClient),
		skillModule.Markdown(), cfg.PublicOrigin, usageModule, usageModule)
	if err != nil {
		return service.App{}, fmt.Errorf("init concierge module: %w", err)
	}

	conciergeModule.UseAudit(events)

	if cfg.Concierge.JevAPIKey == "" {
		slog.WarnContext(ctx, "concierge disabled: no jev api key")
	}

	if cfg.Concierge.AnthropicAPIKey == "" {
		slog.WarnContext(ctx, "concierge actions disabled: no anthropic api key")
	}

	slog.InfoContext(ctx, "modules ready", "modules", []string{"skill", "tools", "concierge", "usage"})

	trustedUser, trustedRole := auth.TrustedHeader(cfg.Auth.UserIDHeader), auth.TrustedRole(cfg.Auth.RoleHeader)
	signedIn := service.Router{Mux: http.NewServeMux(), Middleware: func(next http.Handler) http.Handler {
		return trustedUser(trustedRole(next))
	}}
	mux := signedIn.Mux
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	skillModule.Routes(mux)
	toolsModule.Routes(signedIn)
	conciergeModule.Routes(signedIn)
	usageModule.Routes(signedIn)

	srv := grpcx.NewServer(grpc.ChainUnaryInterceptor(audit.UnaryActor))
	assistantv1.RegisterUserDataServiceServer(srv, userData{
		concierge: conciergeModule, usage: usageModule, events: events,
	})
	assistantv1.RegisterAdminServiceServer(srv, adminServer{
		concierge: conciergeModule.Service(), usage: usageModule.Service(),
	})
	auditgrpc.Register(srv, events)
	healthpb.RegisterHealthServer(srv, health.NewServer())

	return service.App{
		HTTP:       service.Handler(mux),
		GRPC:       srv,
		GRPCConfig: cfg.GRPC,
		Workers: []func(context.Context) error{
			conciergeModule.Run, usageModule.Run, events.Janitor(cfg.Audit.Retention, cfg.Audit.PurgeEvery),
		},
	}, nil
}
