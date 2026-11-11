package postgres

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	dbgen "github.com/aretedu/mneme-cards/internal/cards/adapter/out/postgres/sqlc"
	"github.com/aretedu/mneme-cards/internal/cards/domain"
	"github.com/aretedu/mneme-cards/internal/cards/usecase"
)

type Querier = dbgen.DBTX

type Repository struct {
	queries *dbgen.Queries
}

func NewRepository(db Querier) *Repository {
	return &Repository{queries: dbgen.New(db)}
}

func (r *Repository) Insert(ctx context.Context, card domain.Card) error {
	err := r.queries.InsertCard(ctx, dbgen.InsertCardParams{
		ID:        card.ID,
		UserID:    card.UserID,
		DeckID:    card.DeckID,
		Title:     card.Title,
		Content:   card.Content,
		CreatedAt: card.CreatedAt,
		UpdatedAt: card.UpdatedAt,
	})
	if err != nil {
		return fmt.Errorf("insert into cards: %w", err)
	}
	return nil
}

func (r *Repository) Get(ctx context.Context, userID, id uuid.UUID) (domain.Card, error) {
	row, err := r.queries.GetCard(ctx, dbgen.GetCardParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Card{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Card{}, fmt.Errorf("select card: %w", err)
	}
	return toDomain(row), nil
}

func (r *Repository) List(ctx context.Context, userID uuid.UUID, filter usecase.ListFilter) ([]domain.Card, error) {
	var (
		rows []dbgen.Card
		err  error
	)
	if filter.DeckID != nil {
		rows, err = r.queries.ListCardsByDeck(ctx, dbgen.ListCardsByDeckParams{UserID: userID, DeckID: *filter.DeckID})
	} else {
		rows, err = r.queries.ListCards(ctx, userID)
	}
	if err != nil {
		return nil, fmt.Errorf("select cards: %w", err)
	}

	cards := make([]domain.Card, 0, len(rows))
	for _, row := range rows {
		cards = append(cards, toDomain(row))
	}
	return cards, nil
}

func (r *Repository) ListIDsByDeck(ctx context.Context, userID, deckID uuid.UUID) ([]uuid.UUID, error) {
	ids, err := r.queries.ListCardIDsByDeck(ctx, dbgen.ListCardIDsByDeckParams{UserID: userID, DeckID: deckID})
	if err != nil {
		return nil, fmt.Errorf("select card ids: %w", err)
	}
	return ids, nil
}

func (r *Repository) Update(ctx context.Context, card domain.Card) error {
	affected, err := r.queries.UpdateCard(ctx, dbgen.UpdateCardParams{
		ID:        card.ID,
		UserID:    card.UserID,
		DeckID:    card.DeckID,
		Title:     card.Title,
		Content:   card.Content,
		UpdatedAt: card.UpdatedAt,
	})
	if err != nil {
		return fmt.Errorf("update cards: %w", err)
	}
	if affected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, userID, id uuid.UUID) error {
	affected, err := r.queries.DeleteCard(ctx, dbgen.DeleteCardParams{ID: id, UserID: userID})
	if err != nil {
		return fmt.Errorf("delete from cards: %w", err)
	}
	if affected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *Repository) DeleteByDeck(ctx context.Context, userID, deckID uuid.UUID) error {
	if err := r.queries.DeleteCardsByDeck(ctx, dbgen.DeleteCardsByDeckParams{UserID: userID, DeckID: deckID}); err != nil {
		return fmt.Errorf("delete deck cards: %w", err)
	}
	return nil
}

func toDomain(row dbgen.Card) domain.Card {
	return domain.Card{
		ID:        row.ID,
		UserID:    row.UserID,
		DeckID:    row.DeckID,
		Title:     row.Title,
		Content:   row.Content,
		CreatedAt: row.CreatedAt.UTC(),
		UpdatedAt: row.UpdatedAt.UTC(),
	}
}
