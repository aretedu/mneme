package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	"github.com/aretedu/mneme-audio/internal/lessons"
	"github.com/aretedu/mneme-audio/internal/lessons/adapter/out/cards"
	"github.com/aretedu/mneme-audio/internal/speech"
	"github.com/aretedu/mneme-audio/internal/speech/adapter/out/drive"
	"github.com/aretedu/mneme-audio/internal/speech/adapter/out/espeak"
	"github.com/aretedu/mneme-audio/internal/speech/adapter/out/ffmpeg"
	"github.com/aretedu/mneme-audio/internal/speech/adapter/out/sherpa"
	"github.com/aretedu/mneme-audio/internal/speech/catalog"
	audiov1 "github.com/aretedu/mneme-contracts/gen/go/mneme/audio/v1"
	cardsv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/cards/v1"
	drivev1 "github.com/aretedu/mneme-contracts/gen/go/mneme/drive/v1"
	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/grpcx"
	"github.com/aretedu/mneme-kit/httpserver"
	"github.com/aretedu/mneme-kit/httpx"
	"github.com/aretedu/mneme-kit/logging"
	"github.com/aretedu/mneme-kit/postgres"
	"github.com/aretedu/mneme-kit/telemetry"
)

type App struct {
	cfg     Config
	handler http.Handler
	grpc    *grpc.Server
	lessons *lessons.Module
	closers []func()
}

func Run(ctx context.Context) error {
	slog.SetDefault(logging.New(os.Stdout, logging.Config{}))

	cfg, err := LoadConfig(nil)
	if err != nil {
		return err
	}
	tel, err := telemetry.Setup(ctx, cfg.Telemetry)
	if err != nil {
		return fmt.Errorf("set up telemetry: %w", err)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cfg.HTTP.ShutdownTimeout)
		defer cancel()
		if err := tel.Shutdown(shutdownCtx); err != nil {
			slog.Error("telemetry shutdown failed", "err", err)
		}
	}()

	slog.SetDefault(logging.New(os.Stdout, cfg.Log.Logging(), tel.LogHandler()))
	slog.Info("config loaded",
		"log_level", cfg.Log.Level.String(),
		"http_addr", cfg.HTTP.Addr,
		"grpc_addr", cfg.GRPC.Addr,
		"models_dir", cfg.Speech.ModelsDir,
		"threads", cfg.Speech.Threads,
		"loaded_models", cfg.Speech.LoadedModels,
		"workers", cfg.Lessons.Workers,
	)

	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	context.AfterFunc(ctx, stop)

	a, err := New(ctx, cfg)
	if err != nil {
		return err
	}

	err = a.Serve(ctx)
	a.Close()
	if err != nil {
		return err
	}
	slog.Info("app stopped")
	return nil
}

func New(ctx context.Context, cfg Config) (_ *App, err error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	a := &App{cfg: cfg}
	defer func() {
		if err != nil {
			a.Close()
		}
	}()

	all, err := catalog.Voices()
	if err != nil {
		return nil, err
	}
	voices, missing := catalog.Installed(all, cfg.Speech.ModelsDir)
	if len(missing) > 0 {
		slog.WarnContext(ctx, "voices without models are disabled", "voices", missing, "models_dir", cfg.Speech.ModelsDir)
	}
	if len(voices) == 0 {
		return nil, errors.New("no voice models found; run task models")
	}
	phonemizer := espeak.New(cfg.Speech.EspeakPath)
	if err := phonemizer.Check(ctx); err != nil {
		return nil, fmt.Errorf("espeak-ng is not usable: %w", err)
	}
	engine := sherpa.New(sherpa.Config{ModelsDir: cfg.Speech.ModelsDir, Threads: cfg.Speech.Threads, MaxLoaded: cfg.Speech.LoadedModels})
	a.onClose(engine.Close)
	codec := ffmpeg.New(cfg.Speech.FFmpegPath, cfg.Speech.OpusBitrate)

	speechPool, err := a.connect(ctx, "speech", cfg.Speech.DatabaseURL)
	if err != nil {
		return nil, err
	}
	lessonsPool, err := a.connect(ctx, "lessons", cfg.Lessons.DatabaseURL)
	if err != nil {
		return nil, err
	}

	driveConn, err := grpcx.Dial(cfg.Drive.GRPCTarget)
	if err != nil {
		return nil, fmt.Errorf("connect drive: %w", err)
	}
	a.onClose(func() { _ = driveConn.Close() })
	cardsConn, err := grpcx.Dial(cfg.Cards.GRPCTarget)
	if err != nil {
		return nil, fmt.Errorf("connect cards: %w", err)
	}
	a.onClose(func() { _ = cardsConn.Close() })
	files := drive.NewFiles(drivev1.NewFileServiceClient(driveConn), cfg.Drive.Timeout)

	speechModule, err := speech.New(cfg.Speech, speechPool, speech.Deps{
		Voices:     voices,
		Engine:     engine,
		Phonemizer: phonemizer,
		Encoder:    codec,
		Files:      files,
	})
	if err != nil {
		return nil, fmt.Errorf("init speech module: %w", err)
	}
	lessonsModule, err := lessons.New(cfg.Lessons, lessonsPool, lessons.Deps{
		Decks:   cards.NewDecks(cardsv1.NewDeckContentServiceClient(cardsConn), cfg.Cards.Timeout),
		Speech:  lessonSpeech{speech: speechModule},
		Encoder: lessonEncoder{encoder: codec},
		Files:   lessonFiles{files: files},
	})
	if err != nil {
		return nil, fmt.Errorf("init lessons module: %w", err)
	}
	a.lessons = lessonsModule
	ids := make([]string, 0, len(voices))
	for _, v := range voices {
		ids = append(ids, v.ID)
	}
	slog.InfoContext(ctx, "modules ready", "modules", []string{"speech", "lessons"}, "voices", ids)

	mux := http.NewServeMux()
	speechModule.Routes(mux)
	lessonsModule.Routes(mux)
	a.handler = Handler(cfg, mux)

	a.grpc = grpcx.NewServer()
	drivev1.RegisterFileOwnerServiceServer(a.grpc, fileOwner{speech: speechModule, lessons: lessonsModule})
	audiov1.RegisterUserDataServiceServer(a.grpc, userData{speech: speechModule, lessons: lessonsModule})
	healthpb.RegisterHealthServer(a.grpc, health.NewServer())
	return a, nil
}

func Handler(cfg Config, routes *http.ServeMux) http.Handler {
	return httpx.Chain(httpx.Routes(routes),
		httpx.Trace,
		httpx.RequestID,
		httpx.AccessLog,
		httpx.Recover,
		httpx.SecureHeaders,
		auth.TrustedHeader(cfg.Auth.UserIDHeader),
	)
}

func (a *App) connect(ctx context.Context, module, databaseURL string) (*pgxpool.Pool, error) {
	pool, err := postgres.Connect(ctx, databaseURL, module)
	if err != nil {
		return nil, fmt.Errorf("connect %s database: %w", module, err)
	}
	a.onClose(pool.Close)
	conn := pool.Config().ConnConfig
	slog.InfoContext(ctx, "database connected", "module", module, "host", conn.Host, "port", conn.Port, "database", conn.Database)
	return pool, nil
}

func (a *App) Serve(ctx context.Context) error {
	group, ctx := errgroup.WithContext(ctx)
	group.Go(func() error { return httpserver.Run(ctx, a.cfg.HTTP.Server(), a.handler) })
	group.Go(func() error { return grpcx.Run(ctx, a.cfg.GRPC, a.grpc) })
	group.Go(func() error { return a.lessons.Run(ctx) })
	return group.Wait()
}

func (a *App) Close() {
	for _, v := range slices.Backward(a.closers) {
		v()
	}
	a.closers = nil
}

func (a *App) onClose(fn func()) {
	a.closers = append(a.closers, fn)
}
