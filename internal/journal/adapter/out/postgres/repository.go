package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
	"uuid"

	"github.com/aretedu/mneme-admin/internal/journal/adapter/out/postgres/sqlc"
	"github.com/aretedu/mneme-admin/internal/journal/domain"
	"github.com/aretedu/mneme-admin/internal/journal/usecase"
)

type Querier = dbgen.DBTX

type Repository struct {
	queries *dbgen.Queries
}

var _ usecase.Repository = (*Repository)(nil)

func NewRepository(db Querier) *Repository {
	return &Repository{queries: dbgen.New(db)}
}

func (r *Repository) InsertAction(ctx context.Context, a domain.Action) error {
	payload, err := json.Marshal(a.Payload)
	if err != nil {
		return fmt.Errorf("encode action payload: %w", err)
	}

	if a.Payload == nil {
		payload = []byte("{}")
	}

	if err := r.queries.InsertAction(ctx, dbgen.InsertActionParams{
		ID: a.ID, AdminID: a.AdminID, TargetUserID: a.TargetUserID, TargetName: a.TargetName, Action: a.Action,
		Reason: a.Reason, Payload: payload, Outcome: string(a.Outcome), Error: a.Error, At: a.At,
	}); err != nil {
		return fmt.Errorf("insert admin action: %w", err)
	}

	return nil
}

func (r *Repository) FinishAction(
	ctx context.Context, id uuid.UUID, outcome domain.Outcome, failure string, at time.Time,
) error {
	n, err := r.queries.FinishAction(ctx, dbgen.FinishActionParams{
		ID: id, Outcome: string(outcome), Error: failure, FinishedAt: &at,
	})
	if err != nil {
		return fmt.Errorf("finish admin action: %w", err)
	}

	if n == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *Repository) Actions(ctx context.Context, target uuid.UUID, limit int) ([]domain.Action, error) {
	rows, err := r.queries.ListActions(ctx, dbgen.ListActionsParams{TargetUserID: target, RowLimit: int32(limit)})
	if err != nil {
		return nil, fmt.Errorf("select admin actions: %w", err)
	}

	out := make([]domain.Action, 0, len(rows))

	for _, row := range rows {
		var payload map[string]any
		if err := json.Unmarshal(row.Payload, &payload); err != nil {
			return nil, fmt.Errorf("decode action payload: %w", err)
		}

		out = append(out, domain.Action{
			ID: row.ID, AdminID: row.AdminID, TargetUserID: row.TargetUserID, TargetName: row.TargetName,
			Action: row.Action, Reason: row.Reason, Payload: payload, Outcome: domain.Outcome(row.Outcome),
			Error: row.Error, At: row.At, FinishedAt: row.FinishedAt,
		})
	}

	return out, nil
}

func (r *Repository) InsertView(ctx context.Context, v domain.View) error {
	if err := r.queries.InsertView(ctx, dbgen.InsertViewParams{
		ID: v.ID, AdminID: v.AdminID, TargetUserID: v.TargetUserID, Section: v.Section, At: v.At,
	}); err != nil {
		return fmt.Errorf("insert admin view: %w", err)
	}

	return nil
}

func (r *Repository) Views(ctx context.Context, target uuid.UUID, limit int) ([]domain.View, error) {
	rows, err := r.queries.ListViews(ctx, dbgen.ListViewsParams{TargetUserID: target, RowLimit: int32(limit)})
	if err != nil {
		return nil, fmt.Errorf("select admin views: %w", err)
	}

	out := make([]domain.View, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.View{
			ID: row.ID, AdminID: row.AdminID, TargetUserID: row.TargetUserID, Section: row.Section, At: row.At,
		})
	}

	return out, nil
}

func (r *Repository) DeleteViewsBefore(ctx context.Context, before time.Time) (int, error) {
	n, err := r.queries.DeleteViewsBefore(ctx, before)
	if err != nil {
		return 0, fmt.Errorf("delete old admin views: %w", err)
	}

	return int(n), nil
}
