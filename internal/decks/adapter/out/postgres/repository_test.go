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

	"github.com/aretedu/mneme-cards/internal/decks/adapter/out/postgres"
	"github.com/aretedu/mneme-cards/internal/decks/domain"
)

const testDatabaseURLEnv = "MNEME_DECKS_TEST_DATABASE_URL"

var (
	base  = time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	owner = uuid.NewV7()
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

	schema := "decks_test_" + strings.ReplaceAll(uuid.NewV7().String(), "-", "")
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

func newDeckOf(t *testing.T, userID uuid.UUID, name string, offset time.Duration) domain.Deck {
	t.Helper()

	deck, err := domain.NewDeck(uuid.NewV7(), userID, name, "about "+name, base.Add(offset))
	require.NoError(t, err)
	return deck
}

func requireSameDeck(t *testing.T, want, got domain.Deck) {
	t.Helper()

	require.Equal(t, want.ID, got.ID)
	require.Equal(t, want.UserID, got.UserID)
	require.Equal(t, want.Name, got.Name)
	require.Equal(t, want.Description, got.Description)
	require.True(t, want.CreatedAt.Equal(got.CreatedAt), "created at: want %v, got %v", want.CreatedAt, got.CreatedAt)
	require.True(t, want.UpdatedAt.Equal(got.UpdatedAt), "updated at: want %v, got %v", want.UpdatedAt, got.UpdatedAt)
}

func TestRepositoryInsertGetExists(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	deck := newDeckOf(t, owner, "a", 0)

	ok, err := repo.Exists(ctx, owner, deck.ID)
	require.NoError(t, err)
	require.False(t, ok)

	require.NoError(t, repo.Insert(ctx, deck))

	got, err := repo.Get(ctx, owner, deck.ID)
	require.NoError(t, err)
	requireSameDeck(t, deck, got)

	ok, err = repo.Exists(ctx, owner, deck.ID)
	require.NoError(t, err)
	require.True(t, ok)
}

func TestRepositoryListOrdersByCreation(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	second := newDeckOf(t, owner, "b", time.Minute)
	first := newDeckOf(t, owner, "a", 0)
	for _, deck := range []domain.Deck{second, first} {
		require.NoError(t, repo.Insert(ctx, deck))
	}

	got, err := repo.List(ctx, owner)

	require.NoError(t, err)
	require.Len(t, got, 2)
	requireSameDeck(t, first, got[0])
	requireSameDeck(t, second, got[1])
}

func TestRepositoryListEmpty(t *testing.T) {
	repo := newRepository(t)

	got, err := repo.List(context.Background(), owner)

	require.NoError(t, err)
	require.NotNil(t, got)
	require.Empty(t, got)
}

func TestRepositoryUpdateAndDelete(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	deck := newDeckOf(t, owner, "a", 0)
	require.NoError(t, repo.Insert(ctx, deck))

	require.NoError(t, deck.Edit("renamed", "", base.Add(time.Hour)))
	require.NoError(t, repo.Update(ctx, deck))

	got, err := repo.Get(ctx, owner, deck.ID)
	require.NoError(t, err)
	requireSameDeck(t, deck, got)

	require.NoError(t, repo.Delete(ctx, owner, deck.ID))
	_, err = repo.Get(ctx, owner, deck.ID)
	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestRepositoryIsolatesUsers(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	stranger := uuid.NewV7()
	theirs := newDeckOf(t, stranger, "theirs", 0)
	require.NoError(t, repo.Insert(ctx, theirs))

	got, err := repo.List(ctx, owner)
	require.NoError(t, err)
	require.Empty(t, got)

	_, err = repo.Get(ctx, owner, theirs.ID)
	require.ErrorIs(t, err, domain.ErrNotFound)
	ok, err := repo.Exists(ctx, owner, theirs.ID)
	require.NoError(t, err)
	require.False(t, ok)

	hijack := theirs
	hijack.UserID = owner
	require.ErrorIs(t, repo.Update(ctx, hijack), domain.ErrNotFound)
	require.ErrorIs(t, repo.Delete(ctx, owner, theirs.ID), domain.ErrNotFound)
}

func TestSchemaEnforcesFieldRules(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	newRaw := func(name string) domain.Deck {
		return domain.Deck{ID: uuid.NewV7(), UserID: owner, Name: name, CreatedAt: base, UpdatedAt: base}
	}

	require.Error(t, repo.Insert(ctx, newRaw("")))
	require.Error(t, repo.Insert(ctx, newRaw(strings.Repeat("я", domain.MaxNameRunes+1))))
	require.NoError(t, repo.Insert(ctx, newRaw(strings.Repeat("я", domain.MaxNameRunes))))
}
