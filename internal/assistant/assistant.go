package assistant

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aretedu/mneme/internal/assistant/concierge"
	conciergeusecase "github.com/aretedu/mneme/internal/assistant/concierge/usecase"
	"github.com/aretedu/mneme/internal/assistant/deckops"
	"github.com/aretedu/mneme/internal/assistant/skill"
	"github.com/aretedu/mneme/internal/assistant/tools"
	"github.com/aretedu/mneme/internal/assistant/usage"
	usageusecase "github.com/aretedu/mneme/internal/assistant/usage/usecase"
	"github.com/aretedu/mneme/kit/audit"
	"github.com/aretedu/mneme/kit/httpx"
	"github.com/aretedu/mneme/kit/service"
)

const (
	version         = "1.0.0"
	maxMCPBodyBytes = 4 << 20
	instructions    = "mneme is a spaced repetition flashcard app. Use these tools to read and change the user's " +
		"decks. Before writing cards call get_deck_format once. Ask the user before deleting cards or decks. Decks " +
		"locked against AI can only be read."
)

type Deps struct {
	PublicOrigin  string
	UserHeader    string
	ScopeHeader   string
	TokenHeader   string
	Cards         deckops.Cards
	Learning      deckops.Learning
	AIDailyMicros func(ctx context.Context, userID uuid.UUID) (int64, error)
}

type Group struct {
	skill     *skill.Module
	tools     *tools.Module
	concierge *concierge.Module
	usage     *usage.Module
	events    *audit.Store
}

func New(ctx context.Context, cfg Config, db *pgxpool.Pool, events *audit.Store, deps Deps) (*Group, error) {
	skillModule, err := skill.New(deps.PublicOrigin)
	if err != nil {
		return nil, fmt.Errorf("init skill module: %w", err)
	}

	limits := plans{lookup: deps.AIDailyMicros, fallback: cfg.Usage.DailyMicros}

	usageModule, err := usage.New(cfg.Usage, db, limits.aiDailyMicros)
	if err != nil {
		return nil, fmt.Errorf("init usage module: %w", err)
	}

	usageModule.UseAudit(events)

	cards := actingAsAssistant{cards: deps.Cards}
	toolsModule := tools.New(cards, tools.Options{
		Version:      version,
		UserHeader:   deps.UserHeader,
		ScopeHeader:  deps.ScopeHeader,
		TokenHeader:  deps.TokenHeader,
		Audit:        events,
		Instructions: instructions,
		Skill:        skillModule.Markdown(),
		Schema:       skillModule.Schema(),
		MaxBodyBytes: maxMCPBodyBytes,
	})

	conciergeModule, err := concierge.New(cfg.Concierge, db, deckops.New(cards), deps.Learning,
		skillModule.Markdown(), deps.PublicOrigin, usageModule, usageModule)
	if err != nil {
		return nil, fmt.Errorf("init concierge module: %w", err)
	}

	conciergeModule.UseAudit(events)

	if cfg.Concierge.JevAPIKey == "" {
		slog.WarnContext(ctx, "concierge disabled: no jev api key")
	}

	if cfg.Concierge.AnthropicAPIKey == "" {
		slog.WarnContext(ctx, "concierge actions disabled: no anthropic api key")
	}

	return &Group{
		skill: skillModule, tools: toolsModule, concierge: conciergeModule, usage: usageModule, events: events,
	}, nil
}

func (g *Group) Handler(signedIn httpx.Middleware) http.Handler {
	mux := http.NewServeMux()
	g.skill.Routes(mux)

	router := service.Router{Mux: mux, Middleware: signedIn}
	g.tools.Routes(router)
	g.concierge.Routes(router)
	g.usage.Routes(router)

	return httpx.Routes(mux)
}

func (g *Group) Workers() []func(context.Context) error {
	return []func(context.Context) error{g.concierge.Run, g.usage.Run}
}

func (g *Group) Concierge() *conciergeusecase.Service {
	return g.concierge.Service()
}

func (g *Group) Usage() *usageusecase.Service {
	return g.usage.Service()
}

func (g *Group) DeleteUserData(ctx context.Context, userID uuid.UUID) error {
	n, err := g.concierge.DeleteUserData(ctx, userID)
	if err != nil {
		return fmt.Errorf("delete assistant data: %w", err)
	}

	spent, err := g.usage.DeleteUserData(ctx, userID)
	if err != nil {
		return fmt.Errorf("delete assistant data: %w", err)
	}

	erased, err := g.events.DeleteUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("delete assistant events: %w", err)
	}

	slog.InfoContext(ctx, "user assistant data deleted", "user_id", userID.String(),
		"records", n+spent+int(erased))

	return nil
}

type plans struct {
	lookup   func(ctx context.Context, userID uuid.UUID) (int64, error)
	fallback int64
}

func (p plans) aiDailyMicros(ctx context.Context, userID uuid.UUID) int64 {
	budget, err := p.lookup(ctx, userID)
	if err != nil {
		slog.WarnContext(ctx, "plan limits unavailable, using the default", "user_id", userID, "err", err)
		return p.fallback
	}

	if budget > 0 {
		return budget
	}

	return p.fallback
}
