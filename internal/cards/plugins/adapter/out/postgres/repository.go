package postgres

import (
	"context"
	"fmt"
	"time"
	"uuid"

	dbgen "github.com/aretedu/mneme/internal/cards/plugins/adapter/out/postgres/sqlc"
)

type Repository struct {
	queries *dbgen.Queries
}

func NewRepository(db dbgen.DBTX) *Repository {
	return &Repository{queries: dbgen.New(db)}
}

func (r *Repository) Choices(ctx context.Context, userID uuid.UUID) (map[string]bool, error) {
	rows, err := r.queries.ListUserPlugins(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("select user plugins: %w", err)
	}

	out := make(map[string]bool, len(rows))
	for _, row := range rows {
		out[row.PluginID] = row.Installed
	}

	return out, nil
}

func (r *Repository) Set(ctx context.Context, userID uuid.UUID, pluginID string, installed bool, at time.Time) error {
	if err := r.queries.SetUserPlugin(ctx, dbgen.SetUserPluginParams{
		UserID: userID, PluginID: pluginID, Installed: installed, UpdatedAt: at,
	}); err != nil {
		return fmt.Errorf("save user plugin: %w", err)
	}

	return nil
}

func (r *Repository) DeleteUser(ctx context.Context, userID uuid.UUID) error {
	if _, err := r.queries.DeleteUserPlugins(ctx, userID); err != nil {
		return fmt.Errorf("delete user plugins: %w", err)
	}

	return nil
}
