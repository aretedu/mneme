package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	dbgen "github.com/aretedu/mneme-audio/internal/speech/adapter/out/postgres/sqlc"
	"github.com/aretedu/mneme-audio/internal/speech/domain"
	"github.com/aretedu/mneme-audio/internal/speech/usecase"
)

type Querier interface {
	dbgen.DBTX
	Begin(ctx context.Context) (pgx.Tx, error)
}

type Repository struct {
	db      Querier
	queries *dbgen.Queries
}

var _ usecase.Repository = (*Repository)(nil)

func NewRepository(db Querier) *Repository {
	return &Repository{db: db, queries: dbgen.New(db)}
}

func (r *Repository) ListCharacters(ctx context.Context, ownerID uuid.UUID) ([]domain.Character, error) {
	rows, err := r.queries.ListCharacters(ctx, ownerID)
	if err != nil {
		return nil, fmt.Errorf("select characters: %w", err)
	}

	out := make([]domain.Character, 0, len(rows))
	for _, row := range rows {
		out = append(out, toCharacter(row))
	}

	return out, nil
}

func (r *Repository) GetCharacter(ctx context.Context, ownerID, id uuid.UUID) (domain.Character, error) {
	row, err := r.queries.GetCharacter(ctx, dbgen.GetCharacterParams{OwnerID: ownerID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Character{}, domain.ErrNotFound
	}

	if err != nil {
		return domain.Character{}, fmt.Errorf("select character: %w", err)
	}

	return toCharacter(row), nil
}

func (r *Repository) CountCharacters(ctx context.Context, ownerID uuid.UUID) (int, error) {
	n, err := r.queries.CountCharacters(ctx, ownerID)
	if err != nil {
		return 0, fmt.Errorf("count characters: %w", err)
	}

	return int(n), nil
}

func (r *Repository) InsertCharacter(ctx context.Context, c domain.Character) error {
	if err := r.queries.InsertCharacter(ctx, dbgen.InsertCharacterParams{
		ID:                c.ID,
		OwnerID:           c.OwnerID,
		Name:              c.Name,
		VoiceID:           c.VoiceID,
		Speed:             c.Params.Speed,
		Pitch:             c.Params.Pitch,
		Pause:             c.Params.Pause,
		Expressiveness:    c.Params.Expressiveness,
		SampleFileID:      c.SampleFileID,
		ConsentAt:         c.ConsentAt,
		CreatedAt:         c.CreatedAt,
		UpdatedAt:         c.UpdatedAt,
		Public:            c.Public(),
		PublishedAt:       c.PublishedAt,
		Copies:            int32(c.Copies),
		OriginCharacterID: originCharacter(c),
		OriginAuthorID:    originAuthor(c),
	}); err != nil {
		return fmt.Errorf("insert character: %w", err)
	}

	return nil
}

func (r *Repository) UpdateCharacter(ctx context.Context, c domain.Character) error {
	n, err := r.queries.UpdateCharacter(ctx, dbgen.UpdateCharacterParams{
		OwnerID:        c.OwnerID,
		ID:             c.ID,
		Name:           c.Name,
		VoiceID:        c.VoiceID,
		Speed:          c.Params.Speed,
		Pitch:          c.Params.Pitch,
		Pause:          c.Params.Pause,
		Expressiveness: c.Params.Expressiveness,
		UpdatedAt:      c.UpdatedAt,
	})
	if err != nil {
		return fmt.Errorf("update character: %w", err)
	}

	if n == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *Repository) DeleteCharacter(ctx context.Context, ownerID, id uuid.UUID) error {
	n, err := r.queries.DeleteCharacter(ctx, dbgen.DeleteCharacterParams{OwnerID: ownerID, ID: id})
	if err != nil {
		return fmt.Errorf("delete character: %w", err)
	}

	if n == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *Repository) DeleteOwner(ctx context.Context, ownerID uuid.UUID) (int, error) {
	if _, err := r.queries.DeleteOwnerChunks(ctx, ownerID); err != nil {
		return 0, fmt.Errorf("delete chunks: %w", err)
	}

	n, err := r.queries.DeleteOwnerCharacters(ctx, ownerID)
	if err != nil {
		return 0, fmt.Errorf("delete characters: %w", err)
	}

	return int(n), nil
}

func toCharacter(row dbgen.Character) domain.Character {
	c := domain.Character{
		ID:      row.ID,
		OwnerID: row.OwnerID,
		Name:    row.Name,
		VoiceID: row.VoiceID,
		Params: domain.Params{
			Speed:          row.Speed,
			Pitch:          row.Pitch,
			Pause:          row.Pause,
			Expressiveness: row.Expressiveness,
		},
		SampleFileID: row.SampleFileID,
		CreatedAt:    row.CreatedAt.UTC(),
		UpdatedAt:    row.UpdatedAt.UTC(),
	}
	if row.ConsentAt != nil {
		at := row.ConsentAt.UTC()
		c.ConsentAt = &at
	}

	if row.PublishedAt != nil {
		at := row.PublishedAt.UTC()
		c.PublishedAt = &at
	}

	c.Copies = int(row.Copies)
	if row.OriginCharacterID != nil && row.OriginAuthorID != nil {
		c.Origin = &domain.CharacterOrigin{CharacterID: *row.OriginCharacterID, AuthorID: *row.OriginAuthorID}
	}

	return c
}

func originCharacter(c domain.Character) *uuid.UUID {
	if c.Origin == nil {
		return nil
	}

	return &c.Origin.CharacterID
}

func originAuthor(c domain.Character) *uuid.UUID {
	if c.Origin == nil {
		return nil
	}

	return &c.Origin.AuthorID
}

func (r *Repository) SetPublic(ctx context.Context, ownerID, id uuid.UUID, publishedAt *time.Time, at time.Time) error {
	n, err := r.queries.SetCharacterPublic(ctx, dbgen.SetCharacterPublicParams{
		OwnerID: ownerID, ID: id, Public: publishedAt != nil, PublishedAt: publishedAt, UpdatedAt: at,
	})
	if err != nil {
		return fmt.Errorf("publish character: %w", err)
	}

	if n == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *Repository) GetPublic(ctx context.Context, id uuid.UUID) (domain.Character, error) {
	row, err := r.queries.GetPublicCharacter(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Character{}, domain.ErrNotFound
	}

	if err != nil {
		return domain.Character{}, fmt.Errorf("select public character: %w", err)
	}

	return toCharacter(row), nil
}

func (r *Repository) ListPublic(ctx context.Context, query string, limit, offset int) ([]domain.Character, error) {
	rows, err := r.queries.ListPublicCharacters(ctx, dbgen.ListPublicCharactersParams{
		Query: escapeLike(query), RowLimit: int32(limit), RowOffset: int32(offset),
	})
	if err != nil {
		return nil, fmt.Errorf("select public characters: %w", err)
	}

	out := make([]domain.Character, 0, len(rows))
	for _, row := range rows {
		out = append(out, toCharacter(row))
	}

	return out, nil
}

func (r *Repository) IncrementCopies(ctx context.Context, id uuid.UUID) error {
	if err := r.queries.IncrementCharacterCopies(ctx, id); err != nil {
		return fmt.Errorf("count character copy: %w", err)
	}

	return nil
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(strings.TrimSpace(s))
}
