package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	drivev1 "github.com/aretedu/mneme-contracts/gen/go/mneme/drive/v1"
	poetryv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/poetry/v1"
	driveclient "github.com/aretedu/mneme-drive/client"
	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/grpcx"
	"github.com/aretedu/mneme-kit/service"
	"github.com/aretedu/mneme-poetry/internal/associations"
	"github.com/aretedu/mneme-poetry/internal/learning"
	"github.com/aretedu/mneme-poetry/internal/poems"
	"github.com/aretedu/mneme-poetry/internal/recordings"
	"github.com/aretedu/mneme-poetry/internal/recordings/adapter/out/drive"
	"github.com/aretedu/mneme-poetry/internal/stress"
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
		"drive_grpc", cfg.Drive.GRPCTarget,
		"stress_dictionary", cfg.Stress.DictionaryPath,
	}
}

func build(ctx context.Context, cfg *Config, rt *service.Runtime) (service.App, error) {
	poemsPool, err := rt.Postgres(ctx, "poems", cfg.Poems.DatabaseURL)
	if err != nil {
		return service.App{}, err
	}

	stressPool, err := rt.Postgres(ctx, "stress", cfg.Stress.DatabaseURL)
	if err != nil {
		return service.App{}, err
	}

	learningPool, err := rt.Postgres(ctx, "learning", cfg.Learning.DatabaseURL)
	if err != nil {
		return service.App{}, err
	}

	associationsPool, err := rt.Postgres(ctx, "associations", cfg.Associations.DatabaseURL)
	if err != nil {
		return service.App{}, err
	}

	recordingsPool, err := rt.Postgres(ctx, "recordings", cfg.Recordings.DatabaseURL)
	if err != nil {
		return service.App{}, err
	}

	driveConn, err := rt.Dial("drive", cfg.Drive.GRPCTarget)
	if err != nil {
		return service.App{}, err
	}

	files := drive.NewFiles(driveclient.New(drivev1.NewFileServiceClient(driveConn), "poetry", cfg.Drive.Timeout))

	stressModule, err := stress.New(cfg.Stress, stressPool)
	if err != nil {
		return service.App{}, fmt.Errorf("init stress module: %w", err)
	}

	poemsModule, err := poems.New(cfg.Poems, poemsPool, stressModule)
	if err != nil {
		return service.App{}, fmt.Errorf("init poems module: %w", err)
	}

	associationsModule, err := associations.New(
		cfg.Associations, associationsPool, associationPoems{poems: poemsModule},
	)
	if err != nil {
		return service.App{}, fmt.Errorf("init associations module: %w", err)
	}

	learningModule, err := learning.New(
		cfg.Learning, learningPool, learningPoems{poems: poemsModule, associations: associationsModule},
	)
	if err != nil {
		return service.App{}, fmt.Errorf("init learning module: %w", err)
	}

	recordingsModule, err := recordings.New(cfg.Recordings, recordingsPool, recordingPoems{poems: poemsModule}, files)
	if err != nil {
		return service.App{}, fmt.Errorf("init recordings module: %w", err)
	}

	poemsModule.OnChange(poemChanged(learningModule, associationsModule))
	poemsModule.OnDelete(recordingsModule.PoemDeleted)
	poemsModule.OnDelete(associationsModule.PoemDeleted)
	poemsModule.OnDelete(learningModule.PoemDeleted)

	slog.InfoContext(ctx, "modules ready",
		"modules", []string{"poems", "stress", "learning", "associations", "recordings"})

	mux := http.NewServeMux()
	poemsModule.Routes(mux)
	stressModule.Routes(mux)
	learningModule.Routes(mux)
	associationsModule.Routes(mux)
	recordingsModule.Routes(mux)

	srv := grpcx.NewServer()
	drivev1.RegisterFileOwnerServiceServer(srv, fileOwner{recordings: recordingsModule})
	poetryv1.RegisterUserDataServiceServer(srv, userData{
		poems:        poemsModule,
		learning:     learningModule,
		associations: associationsModule,
		recordings:   recordingsModule,
	})
	healthpb.RegisterHealthServer(srv, health.NewServer())

	return service.App{
		HTTP:       Handler(*cfg, mux),
		GRPC:       srv,
		GRPCConfig: cfg.GRPC,
		Workers:    []func(context.Context) error{stressModule.Run},
	}, nil
}

func Handler(cfg Config, routes *http.ServeMux) http.Handler {
	return service.Handler(routes, auth.TrustedHeader(cfg.Auth.UserIDHeader))
}
