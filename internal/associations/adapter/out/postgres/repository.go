package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	dbgen "github.com/aretedu/mneme-poetry/internal/associations/adapter/out/postgres/sqlc"
	"github.com/aretedu/mneme-poetry/internal/associations/domain"
	"github.com/aretedu/mneme-poetry/internal/associations/usecase"
)

type Querier = dbgen.DBTX

type Repository struct {
	queries *dbgen.Queries
}

var _ usecase.Repository = (*Repository)(nil)

func NewRepository(db Querier) *Repository {
	return &Repository{queries: dbgen.New(db)}
}

func (r *Repository) Insert(ctx context.Context, a domain.Association) error {
	drawing, err := json.Marshal(a.Drawing)
	if err != nil {
		return fmt.Errorf("encode drawing: %w", err)
	}

	err = r.queries.InsertAssociation(ctx, dbgen.InsertAssociationParams{
		ID:        a.ID,
		UserID:    a.UserID,
		PoemID:    a.PoemID,
		LineStart: int32(a.LineStart),
		LineEnd:   int32(a.LineEnd),
		Anchor:    a.Anchor,
		Detached:  a.Detached,
		Drawing:   drawing,
		CreatedAt: a.CreatedAt,
		UpdatedAt: a.UpdatedAt,
	})
	if err != nil {
		return fmt.Errorf("insert association: %w", err)
	}

	return nil
}

func (r *Repository) Get(ctx context.Context, userID, id uuid.UUID) (domain.Association, error) {
	row, err := r.queries.GetAssociation(ctx, dbgen.GetAssociationParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Association{}, domain.ErrNotFound
	}

	if err != nil {
		return domain.Association{}, fmt.Errorf("select association: %w", err)
	}

	return toDomain(row)
}

func (r *Repository) List(ctx context.Context, userID, poemID uuid.UUID) ([]domain.Association, error) {
	rows, err := r.queries.ListAssociations(ctx, dbgen.ListAssociationsParams{UserID: userID, PoemID: poemID})
	if err != nil {
		return nil, fmt.Errorf("select associations: %w", err)
	}

	out := make([]domain.Association, 0, len(rows))
	for _, row := range rows {
		a, err := toDomain(row)
		if err != nil {
			return nil, err
		}

		out = append(out, a)
	}

	return out, nil
}

func (r *Repository) Count(ctx context.Context, userID, poemID uuid.UUID) (int, error) {
	n, err := r.queries.CountAssociations(ctx, dbgen.CountAssociationsParams{UserID: userID, PoemID: poemID})
	if err != nil {
		return 0, fmt.Errorf("count associations: %w", err)
	}

	return int(n), nil
}

func (r *Repository) Update(ctx context.Context, a domain.Association) error {
	drawing, err := json.Marshal(a.Drawing)
	if err != nil {
		return fmt.Errorf("encode drawing: %w", err)
	}

	n, err := r.queries.UpdateAssociation(ctx, dbgen.UpdateAssociationParams{
		ID:        a.ID,
		UserID:    a.UserID,
		LineStart: int32(a.LineStart),
		LineEnd:   int32(a.LineEnd),
		Anchor:    a.Anchor,
		Detached:  a.Detached,
		Drawing:   drawing,
		UpdatedAt: a.UpdatedAt,
	})
	if err != nil {
		return fmt.Errorf("update association: %w", err)
	}

	if n == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *Repository) Delete(ctx context.Context, userID, id uuid.UUID) error {
	n, err := r.queries.DeleteAssociation(ctx, dbgen.DeleteAssociationParams{ID: id, UserID: userID})
	if err != nil {
		return fmt.Errorf("delete association: %w", err)
	}

	if n == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *Repository) DeletePoem(ctx context.Context, userID, poemID uuid.UUID) (int, error) {
	n, err := r.queries.DeletePoemAssociations(ctx, dbgen.DeletePoemAssociationsParams{UserID: userID, PoemID: poemID})
	if err != nil {
		return 0, fmt.Errorf("delete poem associations: %w", err)
	}

	return int(n), nil
}

func (r *Repository) DeleteUser(ctx context.Context, userID uuid.UUID) (int, error) {
	n, err := r.queries.DeleteUserAssociations(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("delete user associations: %w", err)
	}

	return int(n), nil
}

func toDomain(row dbgen.Association) (domain.Association, error) {
	var drawing domain.Drawing
	if err := json.Unmarshal(row.Drawing, &drawing); err != nil {
		return domain.Association{}, fmt.Errorf("decode drawing %s: %w", row.ID, err)
	}

	return domain.Association{
		ID:        row.ID,
		UserID:    row.UserID,
		PoemID:    row.PoemID,
		LineStart: int(row.LineStart),
		LineEnd:   int(row.LineEnd),
		Anchor:    row.Anchor,
		Detached:  row.Detached,
		Drawing:   drawing,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}, nil
}
