package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	"github.com/aretedu/mneme-cards/internal/cards"
	"github.com/aretedu/mneme-cards/internal/cards/adapter/out/drive"
	"github.com/aretedu/mneme-cards/internal/cards/adapter/out/processor"
	"github.com/aretedu/mneme-cards/internal/decks"
	"github.com/aretedu/mneme-cards/internal/plugins"
	"github.com/aretedu/mneme-cards/internal/registry"
	"github.com/aretedu/mneme-cards/internal/review"
	"github.com/aretedu/mneme-cards/internal/transfer"
	"github.com/aretedu/mneme-cards/internal/transfer/format"
	cardsv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/cards/v1"
	drivev1 "github.com/aretedu/mneme-contracts/gen/go/mneme/drive/v1"
	usersv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/users/v1"
	driveclient "github.com/aretedu/mneme-drive/client"
	"github.com/aretedu/mneme-kit/audit"
	"github.com/aretedu/mneme-kit/audit/auditgrpc"
	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/fetch"
	"github.com/aretedu/mneme-kit/grpcx"
	"github.com/aretedu/mneme-kit/images"
	"github.com/aretedu/mneme-kit/service"
)

type App struct {
	app service.App
	rt  *service.Runtime
}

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
	return []any{"grpc_addr", cfg.GRPC.Addr, "drive_grpc", cfg.Drive.GRPCTarget, "users_grpc", cfg.Users.GRPCTarget}
}

func New(ctx context.Context, cfg Config) (*App, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	rt := &service.Runtime{}

	built, err := build(ctx, &cfg, rt)
	if err != nil {
		rt.Close()
		return nil, err
	}

	return &App{app: built, rt: rt}, nil
}

func (a *App) Serve(ctx context.Context, cfg Config) error {
	return service.Serve(ctx, cfg.HTTP, a.app)
}

func (a *App) Close() {
	a.rt.Close()
}

func build(ctx context.Context, cfg *Config, rt *service.Runtime) (service.App, error) {
	decksPool, err := rt.Postgres(ctx, "decks", cfg.Decks.DatabaseURL)
	if err != nil {
		return service.App{}, err
	}

	cardsPool, err := rt.Postgres(ctx, "cards", cfg.Cards.DatabaseURL)
	if err != nil {
		return service.App{}, err
	}

	reviewPool, err := rt.Postgres(ctx, "review", cfg.Review.DatabaseURL)
	if err != nil {
		return service.App{}, err
	}

	auditPool, err := rt.Postgres(ctx, "audit", cfg.Audit.DatabaseURL)
	if err != nil {
		return service.App{}, err
	}

	events := audit.NewStore(auditPool, "cards")

	driveConn, err := rt.Dial("drive", cfg.Drive.GRPCTarget)
	if err != nil {
		return service.App{}, err
	}

	files := drive.NewFiles(driveclient.New(drivev1.NewFileServiceClient(driveConn), "cards", cfg.Drive.Timeout))
	imageLimits := images.DefaultLimits()
	imageLimits.MaxBytes = cfg.Cards.MaxImageBytes

	pluginsPool, err := rt.Postgres(ctx, "plugins", cfg.Plugins.DatabaseURL)
	if err != nil {
		return service.App{}, err
	}

	pluginsModule, err := plugins.New(pluginsPool)
	if err != nil {
		return service.App{}, fmt.Errorf("init plugins module: %w", err)
	}

	decksModule, err := decks.New(cfg.Decks, decksPool)
	if err != nil {
		return service.App{}, fmt.Errorf("init decks module: %w", err)
	}

	imageProcessor := processor.NewProcessor(imageLimits)

	cardsModule, err := cards.New(cfg.Cards, cardsPool, decksModule, files, imageProcessor, pluginsModule)
	if err != nil {
		return service.App{}, fmt.Errorf("init cards module: %w", err)
	}

	reviewModule, err := review.New(cfg.Review, reviewPool, reviewCards{cards: cardsModule, decks: decksModule})
	if err != nil {
		return service.App{}, fmt.Errorf("init review module: %w", err)
	}

	usersConn, err := rt.Dial("users", cfg.Users.GRPCTarget)
	if err != nil {
		return service.App{}, err
	}

	registryModule := registry.New(
		registryDecks{decks: decksModule},
		registryCards{cards: cardsModule},
		registryAuthors{client: usersv1.NewUserServiceClient(usersConn), timeout: cfg.Users.Timeout},
		registryPlugins{plugins: pluginsModule},
	)

	transferLimits := format.DefaultLimits()
	transferLimits.MaxImageBytes = cfg.Cards.MaxImageBytes
	transferModule := transfer.New(
		transferDecks{decks: decksModule},
		transferCards{cards: cardsModule},
		transferImages{
			processor: imageProcessor, files: files, fetcher: fetch.New(fetchOptions(cfg.Cards.MaxImageBytes)),
		},
		transferLimits,
	)

	decksModule.UseAudit(events)
	cardsModule.UseAudit(events)
	decksModule.OnDelete(cardsModule.DeleteByDeck)
	decksModule.OnDelete(reviewModule.ForgetDeck)
	cardsModule.OnDelete(reviewModule.Forget)

	slog.InfoContext(ctx, "modules ready",
		"modules", []string{"plugins", "decks", "cards", "review", "registry", "transfer"})

	mux := http.NewServeMux()
	pluginsModule.Routes(mux)
	decksModule.Routes(mux)
	cardsModule.Routes(mux)
	reviewModule.Routes(mux)
	registryModule.Routes(mux)
	transferModule.Routes(mux)
	srv := grpcx.NewServer(grpc.ChainUnaryInterceptor(audit.UnaryActor), grpc.ChainStreamInterceptor(audit.StreamActor))
	cardsv1.RegisterUserDataServiceServer(srv, userData{
		decks: decksModule, cards: cardsModule, plugins: pluginsModule, events: events,
	})
	cardsv1.RegisterAdminServiceServer(srv, adminServer{
		decks: decksModule, cards: cardsModule, review: reviewModule, plugins: pluginsModule,
	})
	auditgrpc.Register(srv, events)
	cardsModule.RegisterGRPC(srv)
	cardsv1.RegisterAgentServiceServer(srv, agentServer{
		decks: decksModule, cards: cardsModule, transfer: transferModule,
	})
	healthpb.RegisterHealthServer(srv, health.NewServer())

	return service.App{
		HTTP: Handler(*cfg, mux), GRPC: srv, GRPCConfig: cfg.GRPC,
		Workers: []func(context.Context) error{events.Janitor(cfg.Audit.Retention, cfg.Audit.PurgeEvery)},
	}, nil
}

func Handler(cfg Config, routes *http.ServeMux) http.Handler {
	return service.Handler(routes, auth.TrustedHeader(cfg.Auth.UserIDHeader))
}

func fetchOptions(maxBytes int64) fetch.Options {
	opts := fetch.DefaultOptions()
	opts.MaxBytes = maxBytes
	opts.UserAgent = "mneme-cards/1"

	return opts
}
