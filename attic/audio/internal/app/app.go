package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	"github.com/aretedu/mneme-audio/internal/lessons"
	"github.com/aretedu/mneme-audio/internal/lessons/adapter/out/cards"
	"github.com/aretedu/mneme-audio/internal/lessons/adapter/out/drive"
	"github.com/aretedu/mneme-audio/internal/speech"
	"github.com/aretedu/mneme-audio/internal/speech/adapter/out/espeak"
	"github.com/aretedu/mneme-audio/internal/speech/adapter/out/ffmpeg"
	"github.com/aretedu/mneme-audio/internal/speech/adapter/out/sherpa"
	"github.com/aretedu/mneme-audio/internal/speech/catalog"
	audiov1 "github.com/aretedu/mneme-contracts/gen/go/mneme/audio/v1"
	cardsv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/cards/v1"
	drivev1 "github.com/aretedu/mneme-contracts/gen/go/mneme/drive/v1"
	driveclient "github.com/aretedu/mneme-drive/client"
	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/grpcx"
	"github.com/aretedu/mneme-kit/service"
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
		"models_dir", cfg.Speech.ModelsDir,
		"threads", cfg.Speech.Threads,
		"loaded_models", cfg.Speech.LoadedModels,
		"idle_unload", cfg.Speech.IdleUnload.String(),
		"workers", cfg.Lessons.Workers,
	}
}

func build(ctx context.Context, cfg *Config, rt *service.Runtime) (service.App, error) {
	all, err := catalog.Voices()
	if err != nil {
		return service.App{}, err
	}

	voices, missing := catalog.Installed(all, cfg.Speech.ModelsDir)
	if len(missing) > 0 {
		slog.WarnContext(ctx, "voices without models are disabled",
			"voices", missing, "models_dir", cfg.Speech.ModelsDir)
	}

	if len(voices) == 0 {
		return service.App{}, errors.New("no voice models found; run task models")
	}

	phonemizer := espeak.New(cfg.Speech.EspeakPath)
	if err := phonemizer.Check(ctx); err != nil {
		return service.App{}, fmt.Errorf("espeak-ng is not usable: %w", err)
	}

	engine := sherpa.New(sherpa.Config{
		ModelsDir: cfg.Speech.ModelsDir, Threads: cfg.Speech.Threads,
		MaxLoaded: cfg.Speech.LoadedModels, IdleUnload: cfg.Speech.IdleUnload,
	})
	rt.OnClose(engine.Close)
	codec := ffmpeg.New(cfg.Speech.FFmpegPath, cfg.Speech.OpusBitrate)

	speechPool, err := rt.Postgres(ctx, "speech", cfg.Speech.DatabaseURL)
	if err != nil {
		return service.App{}, err
	}

	lessonsPool, err := rt.Postgres(ctx, "lessons", cfg.Lessons.DatabaseURL)
	if err != nil {
		return service.App{}, err
	}

	driveConn, err := rt.Dial("drive", cfg.Drive.GRPCTarget)
	if err != nil {
		return service.App{}, err
	}

	cardsConn, err := rt.Dial("cards", cfg.Cards.GRPCTarget)
	if err != nil {
		return service.App{}, err
	}

	files := drive.NewFiles(driveclient.New(drivev1.NewFileServiceClient(driveConn), "audio", cfg.Drive.Timeout))

	speechModule, err := speech.New(cfg.Speech, speechPool, speech.Deps{
		Voices:     voices,
		Engine:     engine,
		Phonemizer: phonemizer,
		Encoder:    codec,
	})
	if err != nil {
		return service.App{}, fmt.Errorf("init speech module: %w", err)
	}

	lessonsModule, err := lessons.New(cfg.Lessons, lessonsPool, lessons.Deps{
		Decks:   cards.NewDecks(cardsv1.NewDeckContentServiceClient(cardsConn), cfg.Cards.Timeout),
		Speech:  lessonSpeech{speech: speechModule},
		Encoder: lessonEncoder{encoder: codec},
		Files:   files,
	})
	if err != nil {
		return service.App{}, fmt.Errorf("init lessons module: %w", err)
	}

	ids := make([]string, 0, len(voices))
	for _, v := range voices {
		ids = append(ids, v.ID)
	}

	slog.InfoContext(ctx, "modules ready", "modules", []string{"speech", "lessons"}, "voices", ids)

	mux := http.NewServeMux()
	speechModule.Routes(mux)
	lessonsModule.Routes(mux)

	srv := grpcx.NewServer()
	drivev1.RegisterFileOwnerServiceServer(srv, fileOwner{lessons: lessonsModule})
	audiov1.RegisterUserDataServiceServer(srv, userData{speech: speechModule, lessons: lessonsModule})
	healthpb.RegisterHealthServer(srv, health.NewServer())

	return service.App{
		HTTP: Handler(*cfg, mux), GRPC: srv, GRPCConfig: cfg.GRPC,
		Workers: []func(context.Context) error{lessonsModule.Run},
	}, nil
}

func Handler(cfg Config, routes *http.ServeMux) http.Handler {
	return service.Handler(routes, auth.TrustedHeader(cfg.Auth.UserIDHeader))
}
