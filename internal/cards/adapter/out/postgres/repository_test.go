package postgres_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-cards/internal/cards/adapter/out/postgres"
	"github.com/aretedu/mneme-cards/internal/cards/domain"
	"github.com/aretedu/mneme-cards/internal/cards/usecase"
)

const testDatabaseURLEnv = "MNEME_CARDS_TEST_DATABASE_URL"

var (
	base  = time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	owner = uuid.NewV7()
	deck  = uuid.NewV7()
)

func newRepository(t *testing.T) *postgres.Repository {
	t.Helper()

	databaseURL := os.Getenv(testDatabaseURLEnv)
	if databaseURL == "" {
		t.Skipf("%s is not set", testDatabaseURLEnv)
	}

	ctx := context.Background()
	admin, err := pgxpool.New(ctx, databaseURL)
	require.NoError(t, err)

	schema := "cards_test_" + strings.ReplaceAll(uuid.NewV7().String(), "-", "")
	_, err = admin.Exec(ctx, "CREATE SCHEMA "+schema)
	if err != nil {
		admin.Close()
	}
	require.NoError(t, err)

	t.Cleanup(func() {
		_, dropErr := admin.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		admin.Close()
		require.NoError(t, dropErr)
	})

	cfg, err := pgxpool.ParseConfig(databaseURL)
	require.NoError(t, err)
	cfg.ConnConfig.RuntimeParams["search_path"] = schema

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	migrations, err := filepath.Glob("migrations/*.up.sql")
	require.NoError(t, err)
	require.NotEmpty(t, migrations)
	for _, file := range migrations {
		migration, err := os.ReadFile(file)
		require.NoError(t, err)
		_, err = pool.Exec(ctx, string(migration))
		require.NoError(t, err, file)
	}

	return postgres.NewRepository(pool)
}

func newCard(t *testing.T, title string, offset time.Duration) domain.Card {
	t.Helper()
	return newCardOf(t, owner, title, offset)
}

func newCardOf(t *testing.T, userID uuid.UUID, title string, offset time.Duration) domain.Card {
	t.Helper()
	return newCardIn(t, userID, deck, title, offset)
}

func newCardIn(t *testing.T, userID, deckID uuid.UUID, title string, offset time.Duration) domain.Card {
	t.Helper()

	card, err := domain.NewCard(uuid.NewV7(), userID, deckID, title, "content of "+title, base.Add(offset))
	require.NoError(t, err)
	return card
}

func requireSameCard(t *testing.T, want, got domain.Card) {
	t.Helper()

	require.Equal(t, want.ID, got.ID)
	require.Equal(t, want.UserID, got.UserID)
	require.Equal(t, want.DeckID, got.DeckID)
	require.Equal(t, want.Title, got.Title)
	require.Equal(t, want.Content, got.Content)
	require.True(t, want.CreatedAt.Equal(got.CreatedAt), "created at: want %v, got %v", want.CreatedAt, got.CreatedAt)
	require.True(t, want.UpdatedAt.Equal(got.UpdatedAt), "updated at: want %v, got %v", want.UpdatedAt, got.UpdatedAt)
}

func TestRepositoryInsertGet(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	card := newCard(t, "a", 0)

	require.NoError(t, repo.Insert(ctx, card))

	got, err := repo.Get(ctx, owner, card.ID)
	require.NoError(t, err)
	requireSameCard(t, card, got)
}

func TestRepositoryInsertDuplicate(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	card := newCard(t, "a", 0)
	require.NoError(t, repo.Insert(ctx, card))

	require.Error(t, repo.Insert(ctx, card))
}

func TestRepositoryListOrdersByCreation(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	third := newCard(t, "c", 2*time.Minute)
	first := newCard(t, "a", 0)
	second := newCard(t, "b", time.Minute)
	for _, card := range []domain.Card{third, first, second} {
		require.NoError(t, repo.Insert(ctx, card))
	}

	got, err := repo.List(ctx, owner, usecase.ListFilter{})

	require.NoError(t, err)
	require.Len(t, got, 3)
	requireSameCard(t, first, got[0])
	requireSameCard(t, second, got[1])
	requireSameCard(t, third, got[2])
}

func TestRepositoryListEmpty(t *testing.T) {
	repo := newRepository(t)

	got, err := repo.List(context.Background(), owner, usecase.ListFilter{})

	require.NoError(t, err)
	require.NotNil(t, got)
	require.Empty(t, got)
}

func TestRepositoryUpdateAndDelete(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	card := newCard(t, "a", 0)
	require.NoError(t, repo.Insert(ctx, card))

	require.NoError(t, card.Edit(uuid.NewV7(), "new title", "new content", base.Add(time.Hour)))
	require.NoError(t, repo.Update(ctx, card))

	got, err := repo.Get(ctx, owner, card.ID)
	require.NoError(t, err)
	requireSameCard(t, card, got)

	require.NoError(t, repo.Delete(ctx, owner, card.ID))
	_, err = repo.Get(ctx, owner, card.ID)
	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestRepositoryMissingCard(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	card := newCard(t, "a", 0)

	_, err := repo.Get(ctx, owner, card.ID)
	require.ErrorIs(t, err, domain.ErrNotFound)
	require.ErrorIs(t, repo.Update(ctx, card), domain.ErrNotFound)
	require.ErrorIs(t, repo.Delete(ctx, owner, card.ID), domain.ErrNotFound)
}

func TestRepositoryIsolatesUsers(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	stranger := uuid.NewV7()
	mine := newCard(t, "mine", 0)
	theirs := newCardOf(t, stranger, "theirs", time.Minute)
	require.NoError(t, repo.Insert(ctx, mine))
	require.NoError(t, repo.Insert(ctx, theirs))

	got, err := repo.List(ctx, owner, usecase.ListFilter{})
	require.NoError(t, err)
	require.Len(t, got, 1)
	requireSameCard(t, mine, got[0])

	_, err = repo.Get(ctx, owner, theirs.ID)
	require.ErrorIs(t, err, domain.ErrNotFound)

	hijack := theirs
	hijack.UserID = owner
	require.NoError(t, hijack.Edit(deck, "stolen", "stolen", base.Add(time.Hour)))
	require.ErrorIs(t, repo.Update(ctx, hijack), domain.ErrNotFound)
	require.ErrorIs(t, repo.Delete(ctx, owner, theirs.ID), domain.ErrNotFound)

	still, err := repo.Get(ctx, stranger, theirs.ID)
	require.NoError(t, err)
	requireSameCard(t, theirs, still)
}

func TestSchemaEnforcesFieldRules(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	newRaw := func(title string) domain.Card {
		return domain.Card{ID: uuid.NewV7(), UserID: owner, DeckID: deck, Title: title, Content: "x", CreatedAt: base, UpdatedAt: base}
	}

	require.Error(t, repo.Insert(ctx, newRaw("")))
	require.Error(t, repo.Insert(ctx, newRaw(strings.Repeat("я", domain.MaxFieldRunes+1))))
	require.NoError(t, repo.Insert(ctx, newRaw(strings.Repeat("я", domain.MaxFieldRunes))))
}

func TestRepositoryDeckScopedQueries(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	other := uuid.NewV7()
	first := newCardIn(t, owner, deck, "a", 0)
	second := newCardIn(t, owner, deck, "b", time.Minute)
	elsewhere := newCardIn(t, owner, other, "c", 2*time.Minute)
	foreign := newCardIn(t, uuid.NewV7(), deck, "d", 3*time.Minute)
	for _, card := range []domain.Card{second, elsewhere, first, foreign} {
		require.NoError(t, repo.Insert(ctx, card))
	}

	got, err := repo.List(ctx, owner, usecase.ListFilter{DeckID: &deck})
	require.NoError(t, err)
	require.Len(t, got, 2)
	requireSameCard(t, first, got[0])
	requireSameCard(t, second, got[1])

	ids, err := repo.ListIDsByDeck(ctx, owner, deck)
	require.NoError(t, err)
	require.ElementsMatch(t, []uuid.UUID{first.ID, second.ID}, ids)

	require.NoError(t, repo.DeleteByDeck(ctx, owner, deck))

	got, err = repo.List(ctx, owner, usecase.ListFilter{})
	require.NoError(t, err)
	require.Len(t, got, 1)
	requireSameCard(t, elsewhere, got[0])

	kept, err := repo.Get(ctx, foreign.UserID, foreign.ID)
	require.NoError(t, err)
	requireSameCard(t, foreign, kept)
}

func TestRepositoryDeleteByEmptyDeck(t *testing.T) {
	repo := newRepository(t)

	require.NoError(t, repo.DeleteByDeck(context.Background(), owner, uuid.NewV7()))
}

func TestRepositoryImages(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	card := newCard(t, "with image", 0)
	require.NoError(t, repo.Insert(ctx, card))
	first := domain.NewImage(uuid.NewV7(), card.ID, owner, uuid.NewV7(), "image/jpeg", 40, 30, 100, base)
	second := domain.NewImage(uuid.NewV7(), card.ID, owner, uuid.NewV7(), "image/png", 20, 10, 50, base)

	previous, err := repo.ReplaceImage(ctx, first)
	require.NoError(t, err)
	require.Nil(t, previous)

	previous, err = repo.ReplaceImage(ctx, second)
	require.NoError(t, err)
	require.Equal(t, first, *previous)

	got, err := repo.Get(ctx, owner, card.ID)
	require.NoError(t, err)
	require.Equal(t, second, *got.Image)

	list, err := repo.List(ctx, owner, usecase.ListFilter{})
	require.NoError(t, err)
	require.Equal(t, second.ID, list[0].Image.ID)

	files, err := repo.ImageFilesByDeck(ctx, owner, deck)
	require.NoError(t, err)
	require.Equal(t, []uuid.UUID{second.FileID}, files)

	released, err := repo.ReleaseFiles(ctx, uuid.NewV7(), []uuid.UUID{second.FileID})
	require.NoError(t, err)
	require.Zero(t, released)

	_, err = repo.RemoveImage(ctx, uuid.NewV7(), card.ID)
	require.ErrorIs(t, err, domain.ErrImageNotFound)
	removed, err := repo.RemoveImage(ctx, owner, card.ID)
	require.NoError(t, err)
	require.Equal(t, second, removed)
	_, err = repo.RemoveImage(ctx, owner, card.ID)
	require.ErrorIs(t, err, domain.ErrImageNotFound)

	third := domain.NewImage(uuid.NewV7(), card.ID, owner, uuid.NewV7(), "image/png", 20, 10, 50, base)
	_, err = repo.ReplaceImage(ctx, third)
	require.NoError(t, err)
	released, err = repo.ReleaseFiles(ctx, owner, []uuid.UUID{third.FileID, uuid.NewV7()})
	require.NoError(t, err)
	require.Equal(t, 1, released)
	got, err = repo.Get(ctx, owner, card.ID)
	require.NoError(t, err)
	require.Nil(t, got.Image)
}

func TestRepositoryDeletingCardDropsImageRow(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	card := newCard(t, "a", 0)
	require.NoError(t, repo.Insert(ctx, card))
	_, err := repo.ReplaceImage(ctx, domain.NewImage(uuid.NewV7(), card.ID, owner, uuid.NewV7(), "image/jpeg", 1, 1, 1, base))
	require.NoError(t, err)

	require.NoError(t, repo.Delete(ctx, owner, card.ID))

	images, err := repo.ImagesOf(ctx, []uuid.UUID{card.ID})
	require.NoError(t, err)
	require.Empty(t, images)
}

func TestRepositoryInsertManyIsAtomic(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	a := newCard(t, "a", 0)
	image := domain.NewImage(uuid.NewV7(), a.ID, owner, uuid.NewV7(), "image/jpeg", 2, 2, 9, base)
	a.Image = &image
	b := newCard(t, "b", time.Minute)

	require.NoError(t, repo.InsertMany(ctx, []domain.Card{a, b}))

	cards, err := repo.ListDeck(ctx, deck)
	require.NoError(t, err)
	require.Len(t, cards, 2)
	require.Equal(t, image, *cards[0].Image)
	require.Nil(t, cards[1].Image)

	c := newCard(t, "c", 2*time.Minute)
	duplicate := b
	err = repo.InsertMany(ctx, []domain.Card{c, duplicate})
	require.Error(t, err)
	_, err = repo.Get(ctx, owner, c.ID)
	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestRepositoryDeckScopedReads(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	other := uuid.NewV7()
	a := newCard(t, "a", 0)
	b := newCardIn(t, uuid.NewV7(), other, "b", time.Minute)
	require.NoError(t, repo.InsertMany(ctx, []domain.Card{a, b}))

	got, err := repo.GetInDeck(ctx, deck, a.ID)
	require.NoError(t, err)
	requireSameCard(t, a, got)
	_, err = repo.GetInDeck(ctx, other, a.ID)
	require.ErrorIs(t, err, domain.ErrNotFound)

	counts, err := repo.CountByDecks(ctx, []uuid.UUID{deck, other, uuid.NewV7()})
	require.NoError(t, err)
	require.Equal(t, map[uuid.UUID]int{deck: 1, other: 1}, counts)
}

func TestRepositoryApplyDeck(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	keep, edit, gone := newCard(t, "keep", 0), newCard(t, "edit", time.Second), newCard(t, "gone", 2*time.Second)
	for _, card := range []domain.Card{keep, edit, gone} {
		require.NoError(t, repo.Insert(ctx, card))
	}
	keepImage := domain.NewImage(uuid.NewV7(), keep.ID, owner, uuid.NewV7(), "image/jpeg", 4, 3, 10, base)
	goneImage := domain.NewImage(uuid.NewV7(), gone.ID, owner, uuid.NewV7(), "image/jpeg", 4, 3, 10, base)
	_, err := repo.ReplaceImage(ctx, keepImage)
	require.NoError(t, err)
	_, err = repo.ReplaceImage(ctx, goneImage)
	require.NoError(t, err)
	require.NoError(t, edit.Edit(deck, "edited", "new content", base.Add(time.Hour)))
	added := newCard(t, "added", 3*time.Second)
	addedImage := domain.NewImage(uuid.NewV7(), added.ID, owner, uuid.NewV7(), "image/png", 2, 2, 5, base)
	editImage := domain.NewImage(uuid.NewV7(), edit.ID, owner, uuid.NewV7(), "image/jpeg", 2, 2, 5, base)

	files, err := repo.ApplyDeck(ctx, owner, usecase.DeckChange{
		Inserts:    []domain.Card{added},
		Updates:    []domain.Card{edit},
		Deletes:    []uuid.UUID{gone.ID},
		DropImages: []uuid.UUID{keep.ID},
		Images:     []domain.Image{addedImage, editImage},
	})

	require.NoError(t, err)
	require.ElementsMatch(t, []uuid.UUID{keepImage.FileID, goneImage.FileID}, files)
	list, err := repo.List(ctx, owner, usecase.ListFilter{DeckID: &deck})
	require.NoError(t, err)
	require.Len(t, list, 3)
	require.Equal(t, keep.ID, list[0].ID)
	require.Nil(t, list[0].Image)
	require.Equal(t, "edited", list[1].Title)
	require.Equal(t, editImage.FileID, list[1].Image.FileID)
	require.Equal(t, added.ID, list[2].ID)
	require.Equal(t, addedImage.FileID, list[2].Image.FileID)
}

func TestRepositoryApplyDeckIsAllOrNothing(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	card := newCard(t, "card", 0)
	require.NoError(t, repo.Insert(ctx, card))

	_, err := repo.ApplyDeck(ctx, owner, usecase.DeckChange{Inserts: []domain.Card{newCard(t, "added", time.Second)}, Deletes: []uuid.UUID{card.ID, uuid.NewV7()}})

	require.ErrorIs(t, err, domain.ErrNotFound)
	list, err := repo.List(ctx, owner, usecase.ListFilter{DeckID: &deck})
	require.NoError(t, err)
	require.Len(t, list, 1)
}
