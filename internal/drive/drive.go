package drive

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aretedu/mneme/internal/drive/client"
	"github.com/aretedu/mneme/internal/drive/files"
	"github.com/aretedu/mneme/internal/drive/files/adapter/out/objectstore"
	filesconfig "github.com/aretedu/mneme/internal/drive/files/config"
	"github.com/aretedu/mneme/internal/drive/files/usecase"
	"github.com/aretedu/mneme/kit/audit"
	"github.com/aretedu/mneme/kit/httpx"
	kitstore "github.com/aretedu/mneme/kit/objectstore"
)

const (
	bucketAttempts = 30
	bucketWait     = time.Second
)

type Config struct {
	Storage kitstore.Config    `envPrefix:"STORAGE_"`
	Files   filesconfig.Config `envPrefix:"FILES_"`
}

func (c Config) Validate() error {
	if err := c.Storage.Validate(); err != nil {
		return err
	}

	return c.Files.Validate()
}

type Deps struct {
	Services []string
	Owners   usecase.Owners
	Plans    usecase.Plans
}

type Group struct {
	files  *files.Module
	events *audit.Store
}

func New(ctx context.Context, cfg Config, db *pgxpool.Pool, events *audit.Store, deps Deps) (*Group, error) {
	store, err := kitstore.New(ctx, cfg.Storage)
	if err != nil {
		return nil, fmt.Errorf("init object store: %w", err)
	}

	if err := store.EnsureBucket(ctx, bucketAttempts, bucketWait); err != nil {
		return nil, err
	}

	slog.InfoContext(ctx, "object store ready", "endpoint", cfg.Storage.Endpoint, "bucket", cfg.Storage.Bucket)

	module, err := files.New(cfg.Files, deps.Services, db, objectstore.NewFiles(store), deps.Owners, deps.Plans)
	if err != nil {
		return nil, fmt.Errorf("init files module: %w", err)
	}

	module.UseAudit(events)

	return &Group{files: module, events: events}, nil
}

func (g *Group) Handler(signedIn httpx.Middleware) http.Handler {
	mux := http.NewServeMux()
	g.files.Routes(mux)

	return signedIn(httpx.Routes(mux))
}

func (g *Group) Service() *usecase.Service {
	return g.files.Service()
}

func (g *Group) Client(service string) *client.Client {
	return client.New(g.files.Service(), service)
}

func (g *Group) DeleteUserData(ctx context.Context, userID uuid.UUID) error {
	if _, err := g.files.DeleteUserData(ctx, userID); err != nil {
		return fmt.Errorf("delete drive data: %w", err)
	}

	if _, err := g.events.DeleteUser(ctx, userID); err != nil {
		return fmt.Errorf("delete drive events: %w", err)
	}

	return nil
}
