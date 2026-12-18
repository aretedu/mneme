package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	dbgen "github.com/aretedu/mneme/internal/cards/cards/adapter/out/postgres/sqlc"
	"github.com/aretedu/mneme/internal/cards/cards/domain"
	"github.com/aretedu/mneme/internal/cards/cards/usecase"
	"github.com/aretedu/mneme/internal/cards/content"
)

type Querier interface {
	dbgen.DBTX
	Begin(ctx context.Context) (pgx.Tx, error)
}

type Repository struct {
	db      Querier
	queries *dbgen.Queries
}

func NewRepository(db Querier) *Repository {
	return &Repository{db: db, queries: dbgen.New(db)}
}

func (r *Repository) Insert(ctx context.Context, card domain.Card) error {
	return insertCard(ctx, r.queries, card)
}

func insertCard(ctx context.Context, q *dbgen.Queries, card domain.Card) error {
	front, back, err := documents(card)
	if err != nil {
		return err
	}

	err = q.InsertCard(ctx, dbgen.InsertCardParams{
		Front:     front,
		Back:      back,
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

	card, err := toDomain(row)
	if err != nil {
		return domain.Card{}, err
	}

	cards, err := r.withImages(ctx, []domain.Card{card})
	if err != nil {
		return domain.Card{}, err
	}

	return cards[0], nil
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
		card, err := toDomain(row)
		if err != nil {
			return nil, err
		}

		cards = append(cards, card)
	}

	return r.withImages(ctx, cards)
}

func (r *Repository) ListIDsByDeck(ctx context.Context, userID, deckID uuid.UUID) ([]uuid.UUID, error) {
	ids, err := r.queries.ListCardIDsByDeck(ctx, dbgen.ListCardIDsByDeckParams{UserID: userID, DeckID: deckID})
	if err != nil {
		return nil, fmt.Errorf("select card ids: %w", err)
	}

	return ids, nil
}

func (r *Repository) MoveToDeck(
	ctx context.Context, userID, fromDeckID, toDeckID uuid.UUID, cardIDs []uuid.UUID, at time.Time,
) (int, error) {
	n, err := r.queries.MoveCardsToDeck(ctx, dbgen.MoveCardsToDeckParams{
		UserID: userID, FromDeckID: fromDeckID, ToDeckID: toDeckID, CardIds: cardIDs, UpdatedAt: at,
	})
	if err != nil {
		return 0, fmt.Errorf("move cards: %w", err)
	}

	return int(n), nil
}

func (r *Repository) Update(ctx context.Context, card domain.Card) error {
	return updateCard(ctx, r.queries, card)
}

func updateCard(ctx context.Context, q *dbgen.Queries, card domain.Card) error {
	front, back, err := documents(card)
	if err != nil {
		return err
	}

	affected, err := q.UpdateCard(ctx, dbgen.UpdateCardParams{
		Front:     front,
		Back:      back,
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
	if err := r.queries.DeleteCardsByDeck(ctx, dbgen.DeleteCardsByDeckParams{
		UserID: userID, DeckID: deckID,
	}); err != nil {
		return fmt.Errorf("delete deck cards: %w", err)
	}

	return nil
}

func (r *Repository) GetInDeck(ctx context.Context, deckID, cardID uuid.UUID) (domain.Card, error) {
	row, err := r.queries.GetCardInDeck(ctx, dbgen.GetCardInDeckParams{ID: cardID, DeckID: deckID})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Card{}, domain.ErrNotFound
	}

	if err != nil {
		return domain.Card{}, fmt.Errorf("select deck card: %w", err)
	}

	card, err := toDomain(row)
	if err != nil {
		return domain.Card{}, err
	}

	cards, err := r.withImages(ctx, []domain.Card{card})
	if err != nil {
		return domain.Card{}, err
	}

	return cards[0], nil
}

func (r *Repository) ListDeck(ctx context.Context, deckID uuid.UUID) ([]domain.Card, error) {
	rows, err := r.queries.ListDeckCards(ctx, deckID)
	if err != nil {
		return nil, fmt.Errorf("select deck cards: %w", err)
	}

	cards := make([]domain.Card, 0, len(rows))
	for _, row := range rows {
		card, err := toDomain(row)
		if err != nil {
			return nil, err
		}

		cards = append(cards, card)
	}

	return r.withImages(ctx, cards)
}

func (r *Repository) CountByDecks(ctx context.Context, deckIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	rows, err := r.queries.CountDeckCards(ctx, deckIDs)
	if err != nil {
		return nil, fmt.Errorf("count deck cards: %w", err)
	}

	counts := make(map[uuid.UUID]int, len(rows))
	for _, row := range rows {
		counts[row.DeckID] = int(row.Cards)
	}

	return counts, nil
}

func (r *Repository) ReplaceImage(ctx context.Context, image domain.Image) (*domain.Image, error) {
	var previous *domain.Image
	err := r.inTx(ctx, func(q *dbgen.Queries) error {
		row, err := q.DeleteCardImage(ctx, dbgen.DeleteCardImageParams{CardID: image.CardID, UserID: image.UserID})
		switch {
		case errors.Is(err, pgx.ErrNoRows):
		case err != nil:
			return fmt.Errorf("delete previous image: %w", err)
		default:
			old := imageToDomain(row)
			previous = &old
		}

		return insertImage(ctx, q, image)
	})

	return previous, err
}

func (r *Repository) RemoveImage(ctx context.Context, userID, cardID uuid.UUID) (domain.Image, error) {
	row, err := r.queries.DeleteCardImage(ctx, dbgen.DeleteCardImageParams{CardID: cardID, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Image{}, domain.ErrImageNotFound
	}

	if err != nil {
		return domain.Image{}, fmt.Errorf("delete image: %w", err)
	}

	return imageToDomain(row), nil
}

func (r *Repository) ImagesOf(ctx context.Context, cardIDs []uuid.UUID) ([]domain.Image, error) {
	rows, err := r.queries.ListCardImages(ctx, cardIDs)
	if err != nil {
		return nil, fmt.Errorf("select images: %w", err)
	}

	out := make([]domain.Image, 0, len(rows))
	for _, row := range rows {
		out = append(out, imageToDomain(row))
	}

	return out, nil
}

func (r *Repository) ImageFilesByDeck(ctx context.Context, userID, deckID uuid.UUID) ([]uuid.UUID, error) {
	files, err := r.queries.ListImageFilesByDeck(ctx, dbgen.ListImageFilesByDeckParams{UserID: userID, DeckID: deckID})
	if err != nil {
		return nil, fmt.Errorf("select image files: %w", err)
	}

	return files, nil
}

func (r *Repository) ReleaseFiles(ctx context.Context, userID uuid.UUID, fileIDs []uuid.UUID) (int, error) {
	released, err := r.queries.DeleteImagesByFiles(ctx, dbgen.DeleteImagesByFilesParams{
		UserID: userID, FileIds: fileIDs,
	})
	if err != nil {
		return 0, fmt.Errorf("delete images by files: %w", err)
	}

	return len(released), nil
}

func (r *Repository) InsertMany(ctx context.Context, cards []domain.Card) error {
	return r.inTx(ctx, func(q *dbgen.Queries) error {
		for _, card := range cards {
			if err := insertCard(ctx, q, card); err != nil {
				return err
			}

			if card.Image != nil {
				if err := insertImage(ctx, q, *card.Image); err != nil {
					return err
				}
			}
		}

		return nil
	})
}

func (r *Repository) ApplyDeck(ctx context.Context, userID uuid.UUID, change usecase.DeckChange) ([]uuid.UUID, error) {
	var files []uuid.UUID

	err := r.inTx(ctx, func(q *dbgen.Queries) error {
		for _, cardID := range append(slices.Clone(change.DropImages), change.Deletes...) {
			row, err := q.DeleteCardImage(ctx, dbgen.DeleteCardImageParams{CardID: cardID, UserID: userID})
			switch {
			case errors.Is(err, pgx.ErrNoRows):
			case err != nil:
				return fmt.Errorf("delete image of card %s: %w", cardID, err)
			default:
				files = append(files, row.FileID)
			}
		}

		for _, id := range change.Deletes {
			affected, err := q.DeleteCard(ctx, dbgen.DeleteCardParams{ID: id, UserID: userID})
			if err != nil {
				return fmt.Errorf("delete card %s: %w", id, err)
			}

			if affected == 0 {
				return domain.ErrNotFound
			}
		}

		for _, card := range change.Updates {
			if err := updateCard(ctx, q, card); err != nil {
				return err
			}
		}

		for _, card := range change.Inserts {
			if err := insertCard(ctx, q, card); err != nil {
				return err
			}
		}

		for _, image := range change.Images {
			if err := insertImage(ctx, q, image); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return files, nil
}

func (r *Repository) withImages(ctx context.Context, cards []domain.Card) ([]domain.Card, error) {
	if len(cards) == 0 {
		return cards, nil
	}

	ids := make([]uuid.UUID, 0, len(cards))
	for _, card := range cards {
		ids = append(ids, card.ID)
	}

	images, err := r.ImagesOf(ctx, ids)
	if err != nil {
		return nil, err
	}

	byCard := make(map[uuid.UUID]domain.Image, len(images))
	for _, image := range images {
		byCard[image.CardID] = image
	}

	for i := range cards {
		if image, ok := byCard[cards[i].ID]; ok {
			cards[i].Image = &image
		}
	}

	return cards, nil
}

func (r *Repository) inTx(ctx context.Context, fn func(q *dbgen.Queries) error) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	defer func() { _ = tx.Rollback(ctx) }()

	if err := fn(r.queries.WithTx(tx)); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

func insertImage(ctx context.Context, q *dbgen.Queries, image domain.Image) error {
	err := q.InsertCardImage(ctx, dbgen.InsertCardImageParams{
		ID:          image.ID,
		CardID:      image.CardID,
		UserID:      image.UserID,
		FileID:      image.FileID,
		ContentType: image.ContentType,
		Width:       int32(image.Width),
		Height:      int32(image.Height),
		SizeBytes:   image.Size,
		CreatedAt:   image.CreatedAt,
	})
	if err != nil {
		return fmt.Errorf("insert image: %w", err)
	}

	return nil
}

func imageToDomain(row dbgen.CardImage) domain.Image {
	return domain.Image{
		ID:          row.ID,
		CardID:      row.CardID,
		UserID:      row.UserID,
		FileID:      row.FileID,
		ContentType: row.ContentType,
		Width:       int(row.Width),
		Height:      int(row.Height),
		Size:        row.SizeBytes,
		CreatedAt:   row.CreatedAt.UTC(),
	}
}

func toDomain(row dbgen.Card) (domain.Card, error) {
	card := domain.Card{
		ID:        row.ID,
		UserID:    row.UserID,
		DeckID:    row.DeckID,
		Title:     row.Title,
		Content:   row.Content,
		CreatedAt: row.CreatedAt.UTC(),
		UpdatedAt: row.UpdatedAt.UTC(),
	}
	if err := json.Unmarshal(row.Front, &card.Front); err != nil {
		return domain.Card{}, fmt.Errorf("decode front of card %s: %w", row.ID, err)
	}

	if err := json.Unmarshal(row.Back, &card.Back); err != nil {
		return domain.Card{}, fmt.Errorf("decode back of card %s: %w", row.ID, err)
	}

	return card, nil
}

func documents(card domain.Card) ([]byte, []byte, error) {
	if card.Front.Blocks == nil {
		card.Front.Blocks = []content.BlockNode{}
	}

	if card.Back.Blocks == nil {
		card.Back.Blocks = []content.BlockNode{}
	}

	front, err := json.Marshal(card.Front)
	if err != nil {
		return nil, nil, fmt.Errorf("encode front: %w", err)
	}

	back, err := json.Marshal(card.Back)
	if err != nil {
		return nil, nil, fmt.Errorf("encode back: %w", err)
	}

	return front, back, nil
}
