package mneme

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aretedu/mneme/internal/admin"
	console "github.com/aretedu/mneme/internal/admin/console/usecase"
	"github.com/aretedu/mneme/internal/assistant"
	"github.com/aretedu/mneme/internal/billing"
	"github.com/aretedu/mneme/internal/cards"
	"github.com/aretedu/mneme/internal/drive"
	"github.com/aretedu/mneme/internal/users"
	"github.com/aretedu/mneme/kit/audit"
	"github.com/aretedu/mneme/kit/auth"
	"github.com/aretedu/mneme/kit/httpx"
	"github.com/aretedu/mneme/kit/postgres"
	"github.com/aretedu/mneme/kit/service"
)

const (
	SchemaUsers     = "users"
	SchemaCards     = "cards"
	SchemaDrive     = "drive"
	SchemaBilling   = "billing"
	SchemaAssistant = "assistant"
	SchemaAdmin     = "admin"
)

func Run(ctx context.Context) error {
	return service.Run(ctx, load, nil, build)
}

func load() (*Config, error) {
	cfg, err := LoadConfig(nil)
	if err != nil {
		return nil, err
	}

	return &cfg, nil
}

func SchemaURL(databaseURL, schema string) (string, error) {
	u, err := url.Parse(databaseURL)
	if err != nil {
		return "", fmt.Errorf("parse database url: %w", err)
	}

	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()

	return u.String(), nil
}

type schemas struct {
	ctx context.Context
	cfg *Config
	rt  *service.Runtime
}

func (s schemas) pool(schema string) (*pgxpool.Pool, *audit.Store, error) {
	databaseURL, err := SchemaURL(s.cfg.DatabaseURL, schema)
	if err != nil {
		return nil, nil, err
	}

	pool, err := s.rt.Postgres(s.ctx, schema, databaseURL)
	if err != nil {
		return nil, nil, err
	}

	return pool, audit.NewStore(pool, schema), nil
}

func build(ctx context.Context, cfg *Config, rt *service.Runtime) (service.App, error) {
	db := schemas{ctx: ctx, cfg: cfg, rt: rt}
	workers := []func(context.Context) error{}
	stores := map[string]*audit.Store{}

	billingPool, billingEvents, err := db.pool(SchemaBilling)
	if err != nil {
		return service.App{}, err
	}

	billingGroup, err := billing.New(cfg.Billing, billingPool, billingEvents)
	if err != nil {
		return service.App{}, err
	}

	owners := &fileOwners{}

	drivePool, driveEvents, err := db.pool(SchemaDrive)
	if err != nil {
		return service.App{}, err
	}

	driveGroup, err := drive.New(ctx, cfg.Drive, drivePool, driveEvents, drive.Deps{
		Services: []string{cards.FileService}, Owners: owners, Plans: storagePlans{billing: billingGroup},
	})
	if err != nil {
		return service.App{}, err
	}

	chain := &userData{billing: billingGroup, drive: driveGroup}

	usersPool, usersEvents, err := db.pool(SchemaUsers)
	if err != nil {
		return service.App{}, err
	}

	usersGroup, err := users.New(cfg.Users, usersPool, usersEvents, cfg.Auth, chain)
	if err != nil {
		return service.App{}, err
	}

	cardsPool, cardsEvents, err := db.pool(SchemaCards)
	if err != nil {
		return service.App{}, err
	}

	cardsGroup, err := cards.New(cfg.Cards, cardsPool, cardsEvents, cards.Deps{
		Files: driveGroup.Client(cards.FileService), Authors: authors{accounts: usersGroup.Accounts()},
	})
	if err != nil {
		return service.App{}, err
	}

	owners.cards = cardsGroup
	chain.cards = cardsGroup

	assistantPool, assistantEvents, err := db.pool(SchemaAssistant)
	if err != nil {
		return service.App{}, err
	}

	assistantGroup, err := assistant.New(ctx, cfg.Assistant, assistantPool, assistantEvents, assistant.Deps{
		PublicOrigin:  cfg.Users.Identity.PublicOrigin,
		UserHeader:    cfg.Auth.UserIDHeader,
		ScopeHeader:   cfg.Users.Agents.ScopeHeader,
		TokenHeader:   cfg.Users.Agents.TokenHeader,
		Cards:         agentDecks{cards: cardsGroup},
		Learning:      agentDecks{cards: cardsGroup},
		AIDailyMicros: aiBudget(billingGroup),
	})
	if err != nil {
		return service.App{}, err
	}

	chain.assistant = assistantGroup

	stores[console.ServiceUsers] = usersEvents
	stores[console.ServiceCards] = cardsEvents
	stores[console.ServiceDrive] = driveEvents
	stores[console.ServiceBilling] = billingEvents
	stores[console.ServiceAssistant] = assistantEvents

	adminPool, _, err := db.pool(SchemaAdmin)
	if err != nil {
		return service.App{}, err
	}

	events := make(map[string]console.Events, len(stores))
	for name, store := range stores {
		events[name] = adminEvents{store: store}
		workers = append(workers, store.Janitor(cfg.Audit.Retention, cfg.Audit.PurgeEvery))
	}

	adminGroup, err := admin.New(cfg.Admin, adminPool, admin.Deps{
		Sources: admin.Sources{
			Users:     adminUsers{users: usersGroup},
			Cards:     adminCards{cards: cardsGroup},
			Drive:     adminDrive{drive: driveGroup},
			Billing:   adminBilling{billing: billingGroup},
			Assistant: adminAssistant{assistant: assistantGroup},
			Events:    events,
		},
		Names:        visitorNames{accounts: usersGroup.Accounts()},
		PublicOrigin: cfg.Users.Identity.PublicOrigin,
	})
	if err != nil {
		return service.App{}, err
	}

	chain.admin = adminGroup

	workers = append(workers, billingGroup.Workers()...)
	workers = append(workers, assistantGroup.Workers()...)
	workers = append(workers, adminGroup.Workers()...)

	slog.InfoContext(ctx, "groups ready", "groups",
		[]string{SchemaBilling, SchemaDrive, SchemaUsers, SchemaCards, SchemaAssistant, SchemaAdmin})

	signedIn := SignedIn(cfg.Auth)

	return service.App{
		HTTP: Handler(Routes{
			Users:     usersGroup.Handler(signedIn),
			Cards:     cardsGroup.Handler(signedIn),
			Drive:     driveGroup.Handler(signedIn),
			Billing:   billingGroup.Handler(signedIn),
			Assistant: assistantGroup.Handler(signedIn),
			Admin:     adminGroup.Handler(signedIn, auth.OptionalHeader(cfg.Auth.UserIDHeader)),
		}),
		Workers: workers,
	}, nil
}

func SignedIn(headers service.Auth) httpx.Middleware {
	user := auth.TrustedHeader(headers.UserIDHeader)
	role := auth.TrustedRole(headers.RoleHeader)

	return func(next http.Handler) http.Handler {
		return user(role(next))
	}
}

type Routes struct {
	Users     http.Handler
	Cards     http.Handler
	Drive     http.Handler
	Billing   http.Handler
	Assistant http.Handler
	Admin     http.Handler
}

func (r Routes) prefixes() map[string]http.Handler {
	return map[string]http.Handler{
		"/auth/":          r.Users,
		"/oauth/":         r.Users,
		"/.well-known/":   r.Users,
		"/api/users/":     r.Users,
		"/mcp":            r.Assistant,
		"/skill/":         r.Assistant,
		"/api/assistant/": r.Assistant,
		"/api/cards":      r.Cards,
		"/api/cards/":     r.Cards,
		"/api/decks":      r.Cards,
		"/api/decks/":     r.Cards,
		"/api/folders":    r.Cards,
		"/api/folders/":   r.Cards,
		"/api/plugins":    r.Cards,
		"/api/plugins/":   r.Cards,
		"/api/review/":    r.Cards,
		"/api/registry/":  r.Cards,
		"/api/drive/":     r.Drive,
		"/api/billing/":   r.Billing,
		"/api/admin/":     r.Admin,
		"/api/visits":     r.Admin,
	}
}

func Handler(routes Routes) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	for prefix, handler := range routes.prefixes() {
		if handler != nil {
			mux.Handle(prefix, handler)
		}
	}

	return httpx.Chain(mux, httpx.Trace, httpx.RequestID, httpx.AccessLog, httpx.Recover, httpx.SecureHeaders)
}

func GrantRole(ctx context.Context, args []string, out io.Writer) error {
	cfg, err := LoadConfig(nil)
	if err != nil {
		return err
	}

	databaseURL, err := SchemaURL(cfg.DatabaseURL, SchemaUsers)
	if err != nil {
		return err
	}

	pool, err := postgres.Connect(ctx, databaseURL, SchemaUsers)
	if err != nil {
		return err
	}
	defer pool.Close()

	return users.GrantRole(ctx, cfg.Users.Accounts, pool, audit.NewStore(pool, SchemaUsers), args, out)
}
