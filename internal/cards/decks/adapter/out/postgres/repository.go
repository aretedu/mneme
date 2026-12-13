package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	dbgen "github.com/aretedu/mneme/internal/cards/decks/adapter/out/postgres/sqlc"
	"github.com/aretedu/mneme/internal/cards/decks/domain"
)

type Querier = dbgen.DBTX

type Repository struct {
	queries *dbgen.Queries
}

func NewRepository(db Querier) *Repository {
	return &Repository{queries: dbgen.New(db)}
}

func (r *Repository) Insert(ctx context.Context, deck domain.Deck) error {
	params := dbgen.InsertDeckParams{
		ID:          deck.ID,
		UserID:      deck.UserID,
		Name:        deck.Name,
		Description: deck.Description,
		CreatedAt:   deck.CreatedAt,
		UpdatedAt:   deck.UpdatedAt,
		Visibility:  string(deck.Visibility),
		ShareToken:  optional(deck.ShareToken),
		PublishedAt: deck.PublishedAt,
		Copies:      int32(deck.Copies),
		FolderID:    deck.FolderID,
	}
	if deck.Origin != nil {
		params.OriginDeckID = &deck.Origin.DeckID
		params.OriginAuthorID = &deck.Origin.AuthorID
	}

	err := r.queries.InsertDeck(ctx, params)
	if err != nil {
		return fmt.Errorf("insert into decks: %w", err)
	}

	return nil
}

func (r *Repository) Get(ctx context.Context, userID, id uuid.UUID) (domain.Deck, error) {
	row, err := r.queries.GetDeck(ctx, dbgen.GetDeckParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Deck{}, domain.ErrNotFound
	}

	if err != nil {
		return domain.Deck{}, fmt.Errorf("select deck: %w", err)
	}

	return toDomain(row), nil
}

func (r *Repository) List(ctx context.Context, userID uuid.UUID) ([]domain.Deck, error) {
	rows, err := r.queries.ListDecks(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("select decks: %w", err)
	}

	decks := make([]domain.Deck, 0, len(rows))
	for _, row := range rows {
		decks = append(decks, toDomain(row))
	}

	return decks, nil
}

func (r *Repository) Update(ctx context.Context, deck domain.Deck) error {
	affected, err := r.queries.UpdateDeck(ctx, dbgen.UpdateDeckParams{
		ID:          deck.ID,
		UserID:      deck.UserID,
		Name:        deck.Name,
		Description: deck.Description,
		UpdatedAt:   deck.UpdatedAt,
		Visibility:  string(deck.Visibility),
		ShareToken:  optional(deck.ShareToken),
		PublishedAt: deck.PublishedAt,
	})
	if err != nil {
		return fmt.Errorf("update decks: %w", err)
	}

	if affected == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *Repository) Delete(ctx context.Context, userID, id uuid.UUID) error {
	affected, err := r.queries.DeleteDeck(ctx, dbgen.DeleteDeckParams{ID: id, UserID: userID})
	if err != nil {
		return fmt.Errorf("delete from decks: %w", err)
	}

	if affected == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *Repository) Exists(ctx context.Context, userID, id uuid.UUID) (bool, error) {
	ok, err := r.queries.DeckExists(ctx, dbgen.DeckExistsParams{ID: id, UserID: userID})
	if err != nil {
		return false, fmt.Errorf("select deck existence: %w", err)
	}

	return ok, nil
}

func (r *Repository) GetPublic(ctx context.Context, id uuid.UUID) (domain.Deck, error) {
	row, err := r.queries.GetPublicDeck(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Deck{}, domain.ErrNotFound
	}

	if err != nil {
		return domain.Deck{}, fmt.Errorf("select public deck: %w", err)
	}

	return toDomain(row), nil
}

func (r *Repository) GetShared(ctx context.Context, token string) (domain.Deck, error) {
	row, err := r.queries.GetSharedDeck(ctx, &token)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Deck{}, domain.ErrNotFound
	}

	if err != nil {
		return domain.Deck{}, fmt.Errorf("select shared deck: %w", err)
	}

	return toDomain(row), nil
}

func (r *Repository) ListPublic(ctx context.Context, query string, limit, offset int) ([]domain.Deck, error) {
	rows, err := r.queries.ListPublicDecks(ctx, dbgen.ListPublicDecksParams{
		Query:     escapeLike(query),
		RowLimit:  int32(limit),
		RowOffset: int32(offset),
	})
	if err != nil {
		return nil, fmt.Errorf("select public decks: %w", err)
	}

	decks := make([]domain.Deck, 0, len(rows))
	for _, row := range rows {
		decks = append(decks, toDomain(row))
	}

	return decks, nil
}

func (r *Repository) IncrementCopies(ctx context.Context, id uuid.UUID) error {
	if err := r.queries.IncrementDeckCopies(ctx, id); err != nil {
		return fmt.Errorf("increment deck copies: %w", err)
	}

	return nil
}

func escapeLike(query string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(query)
}

func optional(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}

func toDomain(row dbgen.Deck) domain.Deck {
	deck := domain.Deck{
		ID:          row.ID,
		UserID:      row.UserID,
		Name:        row.Name,
		Description: row.Description,
		Visibility:  domain.Visibility(row.Visibility),
		Copies:      int(row.Copies),
		FolderID:    row.FolderID,
		AILocked:    row.AiLocked,
		CreatedAt:   row.CreatedAt.UTC(),
		UpdatedAt:   row.UpdatedAt.UTC(),
	}
	if row.ShareToken != nil {
		deck.ShareToken = *row.ShareToken
	}

	if row.PublishedAt != nil {
		published := row.PublishedAt.UTC()
		deck.PublishedAt = &published
	}

	if row.OriginDeckID != nil && row.OriginAuthorID != nil {
		deck.Origin = &domain.Origin{DeckID: *row.OriginDeckID, AuthorID: *row.OriginAuthorID}
	}

	return deck
}

func (r *Repository) MoveDeck(ctx context.Context, userID, deckID uuid.UUID, folderID *uuid.UUID, at time.Time) error {
	n, err := r.queries.MoveDeck(ctx, dbgen.MoveDeckParams{
		ID: deckID, UserID: userID, FolderID: folderID, UpdatedAt: at,
	})
	if err != nil {
		return fmt.Errorf("move deck: %w", err)
	}

	if n == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *Repository) SetAILock(ctx context.Context, userID, deckID uuid.UUID, locked bool) error {
	n, err := r.queries.SetDeckAILock(ctx, dbgen.SetDeckAILockParams{ID: deckID, UserID: userID, AiLocked: locked})
	if err != nil {
		return fmt.Errorf("set deck ai lock: %w", err)
	}

	if n == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *Repository) ListFolders(ctx context.Context, userID uuid.UUID) ([]domain.Folder, error) {
	rows, err := r.queries.ListFolders(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("select folders: %w", err)
	}

	out := make([]domain.Folder, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.Folder{
			ID: row.ID, UserID: row.UserID, ParentID: row.ParentID, Name: row.Name, CreatedAt: row.CreatedAt.UTC(),
			UpdatedAt: row.UpdatedAt.UTC(),
		})
	}

	return out, nil
}

func (r *Repository) InsertFolder(ctx context.Context, f domain.Folder) error {
	if err := r.queries.InsertFolder(ctx, dbgen.InsertFolderParams{
		ID: f.ID, UserID: f.UserID, ParentID: f.ParentID, Name: f.Name, CreatedAt: f.CreatedAt, UpdatedAt: f.UpdatedAt,
	}); err != nil {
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
	empty, err := r.queries.FolderIsEmpty(ctx, dbgen.FolderIsEmptyParams{ID: id, UserID: userID})
	if err != nil {
		return fmt.Errorf("check folder: %w", err)
	}

	if !empty {
		return domain.ErrFolderNotEmpty
	}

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
