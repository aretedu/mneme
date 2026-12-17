package billing

import (
	"context"
	"fmt"
	"net/http"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aretedu/mneme/internal/billing/subscriptions"
	subscriptionsconfig "github.com/aretedu/mneme/internal/billing/subscriptions/config"
	"github.com/aretedu/mneme/internal/billing/subscriptions/usecase"
	"github.com/aretedu/mneme/kit/audit"
	"github.com/aretedu/mneme/kit/httpx"
	"github.com/aretedu/mneme/kit/service"
)

var Defaults = map[string]string{
	"MNEME_SUBSCRIPTIONS_FREE_STORAGE_BYTES":   "134217728",
	"MNEME_SUBSCRIPTIONS_FREE_AI_DAILY_MICROS": "250000",
	"MNEME_SUBSCRIPTIONS_PLUS_STORAGE_BYTES":   "2147483648",
	"MNEME_SUBSCRIPTIONS_PLUS_AI_DAILY_MICROS": "1000000",
	"MNEME_SUBSCRIPTIONS_PLUS_PRICE_MONTH":     "100",
	"MNEME_SUBSCRIPTIONS_PLUS_PRICE_YEAR":      "1000",
	"MNEME_SUBSCRIPTIONS_PRO_STORAGE_BYTES":    "10737418240",
	"MNEME_SUBSCRIPTIONS_PRO_AI_DAILY_MICROS":  "3000000",
	"MNEME_SUBSCRIPTIONS_PRO_PRICE_MONTH":      "500",
	"MNEME_SUBSCRIPTIONS_PRO_PRICE_YEAR":       "5000",
}

type Config struct {
	Subscriptions subscriptionsconfig.Config `envPrefix:"SUBSCRIPTIONS_"`
}

func (c Config) Validate() error {
	return c.Subscriptions.Validate()
}

type Group struct {
	subscriptions *subscriptions.Module
	events        *audit.Store
}

func New(cfg Config, db *pgxpool.Pool, events *audit.Store) (*Group, error) {
	module, err := subscriptions.New(cfg.Subscriptions, db)
	if err != nil {
		return nil, fmt.Errorf("init subscriptions module: %w", err)
	}

	module.UseAudit(events)

	return &Group{subscriptions: module, events: events}, nil
}

func (g *Group) Handler(signedIn httpx.Middleware) http.Handler {
	mux := http.NewServeMux()
	g.subscriptions.PublicRoutes(mux)
	g.subscriptions.Routes(service.Router{Mux: mux, Middleware: signedIn})

	return httpx.Routes(mux)
}

func (g *Group) Workers() []func(context.Context) error {
	return []func(context.Context) error{g.subscriptions.Run}
}

func (g *Group) Service() *usecase.Service {
	return g.subscriptions.Service()
}

func (g *Group) Entitlements(ctx context.Context, userID uuid.UUID) (usecase.Entitlements, error) {
	return g.subscriptions.Service().Entitlements(ctx, userID)
}

func (g *Group) DeleteUserData(ctx context.Context, userID uuid.UUID) error {
	if _, err := g.subscriptions.DeleteUserData(ctx, userID); err != nil {
		return fmt.Errorf("delete billing data: %w", err)
	}

	if _, err := g.events.DeleteUser(ctx, userID); err != nil {
		return fmt.Errorf("delete billing events: %w", err)
	}

	return nil
}
