package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	dbgen "github.com/aretedu/mneme-poetry/internal/poems/adapter/out/postgres/sqlc"
	"github.com/aretedu/mneme-poetry/internal/poems/domain"
	"github.com/aretedu/mneme-poetry/internal/poems/usecase"
)

type Querier = dbgen.DBTX

type Repository struct {
	queries *dbgen.Queries
}

var _ usecase.Repository = (*Repository)(nil)

func NewRepository(db Querier) *Repository {
	return &Repository{queries: dbgen.New(db)}
}

func (r *Repository) Insert(ctx context.Context, p domain.Poem) error {
	err := r.queries.InsertPoem(ctx, dbgen.InsertPoemParams{
		ID:         p.ID,
		UserID:     p.UserID,
		FolderID:   p.FolderID,
		Title:      p.Title,
		Author:     p.Author,
		Authorship: string(p.Authorship),
		Language:   p.Language,
		Source:     p.Source,
		Body:       p.Text,
		Voice:      p.Voice,
		FirstLine:  p.FirstLine,
		Stanzas:    int32(p.Stanzas),
		Lines:      int32(p.Lines),
		Version:    int32(p.Version),
		CreatedAt:  p.CreatedAt,
		UpdatedAt:  p.UpdatedAt,
	})
	if err != nil {
		return fmt.Errorf("insert poem: %w", err)
	}

	return nil
}

func (r *Repository) Get(ctx context.Context, userID, id uuid.UUID) (domain.Poem, error) {
	row, err := r.queries.GetPoem(ctx, dbgen.GetPoemParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Poem{}, domain.ErrNotFound
	}

	if err != nil {
		return domain.Poem{}, fmt.Errorf("select poem: %w", err)
	}

	p := toDomain(dbgen.ListPoemsRow{
		ID: row.ID, UserID: row.UserID, FolderID: row.FolderID, Title: row.Title, Author: row.Author,
		Authorship: row.Authorship, Language: row.Language, Source: row.Source, Voice: row.Voice,
		FirstLine: row.FirstLine, Stanzas: row.Stanzas, Lines: row.Lines, Version: row.Version,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	})
	p.Text = row.Body

	return p, nil
}

func (r *Repository) List(ctx context.Context, userID uuid.UUID) ([]domain.Poem, error) {
	rows, err := r.queries.ListPoems(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("select poems: %w", err)
	}

	out := make([]domain.Poem, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDomain(row))
	}

	return out, nil
}

func (r *Repository) Count(ctx context.Context, userID uuid.UUID) (int, error) {
	n, err := r.queries.CountPoems(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("count poems: %w", err)
	}

	return int(n), nil
}

func (r *Repository) Update(ctx context.Context, p domain.Poem, version int) error {
	n, err := r.queries.UpdatePoem(ctx, dbgen.UpdatePoemParams{
		ID:         p.ID,
		UserID:     p.UserID,
		Version:    int32(version),
		Title:      p.Title,
		Author:     p.Author,
		Authorship: string(p.Authorship),
		Language:   p.Language,
		Source:     p.Source,
		Body:       p.Text,
		Voice:      p.Voice,
		FirstLine:  p.FirstLine,
		Stanzas:    int32(p.Stanzas),
		Lines:      int32(p.Lines),
		UpdatedAt:  p.UpdatedAt,
	})
	if err != nil {
		return fmt.Errorf("update poem: %w", err)
	}

	if n == 0 {
		return domain.ErrConflict
	}

	return nil
}

func (r *Repository) Move(ctx context.Context, userID, id uuid.UUID, folderID *uuid.UUID, at time.Time) error {
	n, err := r.queries.MovePoem(ctx, dbgen.MovePoemParams{ID: id, UserID: userID, FolderID: folderID, UpdatedAt: at})
	if err != nil {
		return fmt.Errorf("move poem: %w", err)
	}

	if n == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *Repository) Delete(ctx context.Context, userID, id uuid.UUID) error {
	n, err := r.queries.DeletePoem(ctx, dbgen.DeletePoemParams{ID: id, UserID: userID})
	if err != nil {
		return fmt.Errorf("delete poem: %w", err)
	}

	if n == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *Repository) DeleteUserPoems(ctx context.Context, userID uuid.UUID) (int, error) {
	n, err := r.queries.DeleteUserPoems(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("delete poems: %w", err)
	}

	return int(n), nil
}

func (r *Repository) ListFolders(ctx context.Context, userID uuid.UUID) ([]domain.Folder, error) {
	rows, err := r.queries.ListFolders(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("select folders: %w", err)
	}

	out := make([]domain.Folder, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.Folder{
			ID: row.ID, UserID: row.UserID, ParentID: row.ParentID, Name: row.Name,
			CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		})
	}

	return out, nil
}

func (r *Repository) InsertFolder(ctx context.Context, f domain.Folder) error {
	err := r.queries.InsertFolder(ctx, dbgen.InsertFolderParams{
		ID: f.ID, UserID: f.UserID, ParentID: f.ParentID, Name: f.Name, CreatedAt: f.CreatedAt, UpdatedAt: f.UpdatedAt,
	})
	if err != nil {
		return fmt.Errorf("insert folder: %w", err)
	}

	return nil
}

func (r *Repository) UpdateFolder(ctx context.Context, f domain.Folder) error {
	n, err := r.queries.UpdateFolder(ctx, dbgen.UpdateFolderParams{
		ID: f.ID, UserID: f.UserID, ParentID: f.ParentID, Name: f.Name, UpdatedAt: f.UpdatedAt,
	})
	if err != nil {
		return fmt.Errorf("update folder: %w", err)
	}

	if n == 0 {
		return domain.ErrFolderNotFound
	}

	return nil
}

func (r *Repository) DeleteFolder(ctx context.Context, userID, id uuid.UUID) error {
	n, err := r.queries.DeleteFolder(ctx, dbgen.DeleteFolderParams{ID: id, UserID: userID})
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23503" {
		return domain.ErrFolderNotEmpty
	}

	if err != nil {
		return fmt.Errorf("delete folder: %w", err)
	}

	if n == 0 {
		return domain.ErrFolderNotFound
	}

	return nil
}

func (r *Repository) DeleteUserFolders(ctx context.Context, userID uuid.UUID) (int, error) {
	n, err := r.queries.DeleteUserFolders(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("delete folders: %w", err)
	}

	return int(n), nil
}

func toDomain(row dbgen.ListPoemsRow) domain.Poem {
	return domain.Poem{
		ID:         row.ID,
		UserID:     row.UserID,
		FolderID:   row.FolderID,
		Title:      row.Title,
		Author:     row.Author,
		Authorship: domain.Authorship(row.Authorship),
		Language:   row.Language,
		Source:     row.Source,
		Voice:      row.Voice,
		FirstLine:  row.FirstLine,
		Stanzas:    int(row.Stanzas),
		Lines:      int(row.Lines),
		Version:    int(row.Version),
		CreatedAt:  row.CreatedAt,
		UpdatedAt:  row.UpdatedAt,
	}
}
