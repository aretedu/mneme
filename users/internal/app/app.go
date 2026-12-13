package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"uuid"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	assistantv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/assistant/v1"
	billingv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/billing/v1"
	cardsv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/cards/v1"
	drivev1 "github.com/aretedu/mneme-contracts/gen/go/mneme/drive/v1"
	usersv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/users/v1"
	"github.com/aretedu/mneme-kit/audit"
	"github.com/aretedu/mneme-kit/audit/auditgrpc"
	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/grpcx"
	"github.com/aretedu/mneme-kit/service"
	"github.com/aretedu/mneme-users/internal/accounts"
	"github.com/aretedu/mneme-users/internal/agents"
	"github.com/aretedu/mneme-users/internal/identity"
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
		"grpc_addr", cfg.GRPC.Addr,
		"public_origin", cfg.Identity.PublicOrigin,
		"google_issuer", cfg.Identity.GoogleIssuer,
		"cards_grpc", cfg.Cards.GRPCTarget,
		"drive_grpc", cfg.Drive.GRPCTarget,
		"assistant_grpc", cfg.Assistant.GRPCTarget,
		"billing_grpc", cfg.Billing.GRPCTarget,
	}
}

func build(ctx context.Context, cfg *Config, rt *service.Runtime) (service.App, error) {
	accountsPool, err := rt.Postgres(ctx, "accounts", cfg.Accounts.DatabaseURL)
	if err != nil {
		return service.App{}, err
	}

	identityPool, err := rt.Postgres(ctx, "identity", cfg.Identity.DatabaseURL)
	if err != nil {
		return service.App{}, err
	}

	agentsPool, err := rt.Postgres(ctx, "agents", cfg.Agents.DatabaseURL)
	if err != nil {
		return service.App{}, err
	}

	auditPool, err := rt.Postgres(ctx, "audit", cfg.Audit.DatabaseURL)
	if err != nil {
		return service.App{}, err
	}

	events := audit.NewStore(auditPool, "users")

	cardsConn, err := rt.Dial("cards", cfg.Cards.GRPCTarget)
	if err != nil {
		return service.App{}, err
	}

	driveConn, err := rt.Dial("drive", cfg.Drive.GRPCTarget)
	if err != nil {
		return service.App{}, err
	}

	assistantConn, err := rt.Dial("assistant", cfg.Assistant.GRPCTarget)
	if err != nil {
		return service.App{}, err
	}

	billingConn, err := rt.Dial("billing", cfg.Billing.GRPCTarget)
	if err != nil {
		return service.App{}, err
	}

	accountsModule, err := accounts.New(cfg.Accounts, accountsPool)
	if err != nil {
		return service.App{}, fmt.Errorf("init accounts module: %w", err)
	}

	identityModule, err := identity.New(
		cfg.Identity, identityPool, identityAccounts{accounts: accountsModule},
		identity.Headers{User: cfg.Auth.UserIDHeader, Role: cfg.Auth.RoleHeader},
	)
	if err != nil {
		return service.App{}, fmt.Errorf("init identity module: %w", err)
	}

	accountsModule.OnDelete(billingData{
		client: billingv1.NewUserDataServiceClient(billingConn), timeout: cfg.Billing.Timeout,
	}.Delete)
	accountsModule.OnDelete(cardsData{
		client: cardsv1.NewUserDataServiceClient(cardsConn), timeout: cfg.Cards.Timeout,
	}.Delete)
	accountsModule.OnDelete(assistantData{
		client: assistantv1.NewUserDataServiceClient(assistantConn), timeout: cfg.Assistant.Timeout,
	}.Delete)
	accountsModule.OnDelete(driveData{
		client: drivev1.NewUserDataServiceClient(driveConn), timeout: cfg.Drive.Timeout,
	}.Delete)

	agentsModule, err := agents.New(cfg.Agents, agentsPool, cfg.Identity.PublicOrigin, cfg.Auth.UserIDHeader)
	if err != nil {
		return service.App{}, fmt.Errorf("init agents module: %w", err)
	}

	accountsModule.OnDelete(identityModule.Forget)
	accountsModule.OnDelete(agentsModule.Forget)
	accountsModule.OnDelete(func(ctx context.Context, userID uuid.UUID) error {
		_, err := events.DeleteUser(ctx, userID)
		return err
	})

	accountsModule.UseAudit(events)
	identityModule.UseAudit(events)
	agentsModule.UseAudit(events)
	slog.InfoContext(ctx, "modules ready", "modules", []string{"accounts", "identity", "agents"})

	mux := http.NewServeMux()
	identityModule.Routes(mux)
	agentsModule.PublicRoutes(mux)
	signedIn := service.Router{Mux: mux, Middleware: auth.TrustedHeader(cfg.Auth.UserIDHeader)}
	accountsModule.Routes(signedIn)
	agentsModule.Routes(signedIn)

	srv := grpcx.NewServer(grpc.ChainUnaryInterceptor(audit.UnaryActor))
	accountsModule.RegisterGRPC(srv)
	usersv1.RegisterAdminServiceServer(srv, adminServer{
		accounts: accountsModule.Service(), sessions: identityModule.Service(), agents: agentsModule.Service(),
	})
	auditgrpc.Register(srv, events)
	healthpb.RegisterHealthServer(srv, health.NewServer())

	return service.App{
		HTTP: service.Handler(mux), GRPC: srv, GRPCConfig: cfg.GRPC,
		Workers: []func(context.Context) error{events.Janitor(cfg.Audit.Retention, cfg.Audit.PurgeEvery)},
	}, nil
}
