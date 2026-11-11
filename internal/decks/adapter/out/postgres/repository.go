package postgres

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	dbgen "github.com/aretedu/mneme-cards/internal/decks/adapter/out/postgres/sqlc"
	"github.com/aretedu/mneme-cards/internal/decks/domain"
)

type Querier = dbgen.DBTX

type Repository struct {
	queries *dbgen.Queries
}

func NewRepository(db Querier) *Repository {
	return &Repository{queries: dbgen.New(db)}
}

func (r *Repository) Insert(ctx context.Context, deck domain.Deck) error {
	err := r.queries.InsertDeck(ctx, dbgen.InsertDeckParams{
		ID:          deck.ID,
		UserID:      deck.UserID,
		Name:        deck.Name,
		Description: deck.Description,
		CreatedAt:   deck.CreatedAt,
		UpdatedAt:   deck.UpdatedAt,
	})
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

func toDomain(row dbgen.Deck) domain.Deck {
	return domain.Deck{
		ID:          row.ID,
		UserID:      row.UserID,
		Name:        row.Name,
		Description: row.Description,
		CreatedAt:   row.CreatedAt.UTC(),
		UpdatedAt:   row.UpdatedAt.UTC(),
	}
}
