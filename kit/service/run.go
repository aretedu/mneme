package service

import (
	"context"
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

	"github.com/aretedu/mneme-kit/grpcx"
	"github.com/aretedu/mneme-kit/httpserver"
	"github.com/aretedu/mneme-kit/httpx"
	"github.com/aretedu/mneme-kit/logging"
	"github.com/aretedu/mneme-kit/postgres"
	"github.com/aretedu/mneme-kit/telemetry"
)

type App struct {
	HTTP       http.Handler
	GRPC       *grpc.Server
	GRPCConfig grpcx.ServerConfig
	Workers    []func(context.Context) error
}

type Runtime struct {
	closers []func()
}

func (r *Runtime) OnClose(fn func()) {
	r.closers = append(r.closers, fn)
}

func (r *Runtime) Close() {
	for _, fn := range slices.Backward(r.closers) {
		fn()
	}

	r.closers = nil
}

func (r *Runtime) Postgres(ctx context.Context, module, databaseURL string) (*pgxpool.Pool, error) {
	pool, err := postgres.Connect(ctx, databaseURL, module)
	if err != nil {
		return nil, fmt.Errorf("connect %s database: %w", module, err)
	}

	r.OnClose(pool.Close)
	conn := pool.Config().ConnConfig
	slog.InfoContext(ctx, "database connected",
		"module", module, "host", conn.Host, "port", conn.Port, "database", conn.Database)

	return pool, nil
}

func (r *Runtime) Dial(name, target string) (*grpc.ClientConn, error) {
	conn, err := grpcx.Dial(target)
	if err != nil {
		return nil, fmt.Errorf("connect %s: %w", name, err)
	}

	r.OnClose(func() { _ = conn.Close() })

	return conn, nil
}

type Build[C any] func(ctx context.Context, cfg C, rt *Runtime) (App, error)

func Run[C Config](ctx context.Context, load func() (C, error), summary func(C) []any, build Build[C]) error {
	slog.SetDefault(logging.New(os.Stdout, logging.Config{}))

	cfg, err := load()
	if err != nil {
		return err
	}

	base := cfg.Common()

	tel, err := telemetry.Setup(ctx, base.Telemetry)
	if err != nil {
		return fmt.Errorf("set up telemetry: %w", err)
	}

	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), base.HTTP.ShutdownTimeout)
		defer cancel()

		if err := tel.Shutdown(shutdownCtx); err != nil {
			slog.Error("telemetry shutdown failed", "err", err)
		}
	}()
	slog.SetDefault(logging.New(os.Stdout, base.Log.Logging(), tel.LogHandler()))

	attrs := []any{
		"service", base.Telemetry.ServiceName,
		"log_level", base.Log.Level.String(),
		"http_addr", base.HTTP.Addr,
		"traces", base.Telemetry.TracesEndpoint != "",
		"metrics", base.Telemetry.MetricsEndpoint != "",
		"otlp_logs", base.Telemetry.LogsEndpoint != "",
	}
	if summary != nil {
		attrs = append(attrs, summary(cfg)...)
	}

	slog.Info("config loaded", attrs...)

	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	rt := &Runtime{}
	defer rt.Close()

	app, err := build(ctx, cfg, rt)
	if err != nil {
		return err
	}

	if err := Serve(ctx, base.HTTP, app); err != nil {
		return err
	}

	slog.Info("app stopped")

	return nil
}

func Serve(ctx context.Context, cfg HTTP, app App) error {
	group, ctx := errgroup.WithContext(ctx)
	if app.HTTP != nil {
		group.Go(func() error { return httpserver.Run(ctx, cfg.Server(), app.HTTP) })
	}

	if app.GRPC != nil {
		group.Go(func() error { return grpcx.Run(ctx, app.GRPCConfig, app.GRPC) })
	}

	for _, worker := range app.Workers {
		group.Go(func() error { return worker(ctx) })
	}

	return group.Wait()
}

func Handler(routes *http.ServeMux, extra ...httpx.Middleware) http.Handler {
	chain := []httpx.Middleware{httpx.Trace, httpx.RequestID, httpx.AccessLog, httpx.Recover, httpx.SecureHeaders}
	return httpx.Chain(httpx.Routes(routes), append(chain, extra...)...)
}

type Router struct {
	Mux        *http.ServeMux
	Middleware httpx.Middleware
}

func (r Router) Handle(pattern string, handler http.Handler) {
	r.Mux.Handle(pattern, r.Middleware(handler))
}
