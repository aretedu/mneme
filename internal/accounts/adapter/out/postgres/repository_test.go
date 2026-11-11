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

	"github.com/aretedu/mneme-users/internal/accounts/adapter/out/postgres"
	"github.com/aretedu/mneme-users/internal/accounts/domain"
)

const testDatabaseURLEnv = "MNEME_ACCOUNTS_TEST_DATABASE_URL"

var (
	base = time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
)

func newDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()

	databaseURL := os.Getenv(testDatabaseURLEnv)
	if databaseURL == "" {
		t.Skipf("%s is not set", testDatabaseURLEnv)
	}

	ctx := context.Background()
	admin, err := pgxpool.New(ctx, databaseURL)
	require.NoError(t, err)

	schema := "accounts_test_" + strings.ReplaceAll(uuid.NewV7().String(), "-", "")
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

	return pool
}

func newRepository(t *testing.T) *postgres.Repository {
	t.Helper()
	return postgres.NewRepository(newDatabase(t))
}

func newUser(t *testing.T, subject string) (domain.User, domain.Identity) {
	t.Helper()
	user, identity, err := domain.NewUser(uuid.NewV7(), domain.ExternalProfile{Provider: "google", Subject: subject, Email: subject + "@example.com", Name: "User " + subject}, base)
	require.NoError(t, err)
	return user, identity
}

func TestRepositoryCreateFindTouch(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	user, identity := newUser(t, "a")

	_, found, err := repo.FindByIdentity(ctx, "google", "a")
	require.NoError(t, err)
	require.False(t, found)

	require.NoError(t, repo.Create(ctx, user, identity))

	got, found, err := repo.FindByIdentity(ctx, "google", "a")
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, user, got)

	require.NoError(t, repo.TouchIdentity(ctx, "google", "a", "new@example.com", base.Add(time.Hour)))
	require.ErrorIs(t, repo.TouchIdentity(ctx, "google", "missing", "x", base), domain.ErrNotFound)
}

func TestRepositoryCreateConflictKeepsNothing(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	first, identity := newUser(t, "a")
	require.NoError(t, repo.Create(ctx, first, identity))
	second, duplicate := newUser(t, "a")

	err := repo.Create(ctx, second, duplicate)

	require.ErrorIs(t, err, domain.ErrConflict)
	_, err = repo.Get(ctx, second.ID)
	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestRepositoryGetListUpdateDelete(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	a, ia := newUser(t, "a")
	b, ib := newUser(t, "b")
	require.NoError(t, repo.Create(ctx, a, ia))
	require.NoError(t, repo.Create(ctx, b, ib))

	got, err := repo.List(ctx, []uuid.UUID{a.ID, b.ID, uuid.NewV7()})
	require.NoError(t, err)
	require.ElementsMatch(t, []domain.User{a, b}, got)

	require.NoError(t, a.Rename("Renamed", base.Add(time.Hour)))
	require.NoError(t, repo.Update(ctx, a))
	stored, err := repo.Get(ctx, a.ID)
	require.NoError(t, err)
	require.Equal(t, a, stored)

	require.NoError(t, repo.Delete(ctx, a.ID))
	_, found, err := repo.FindByIdentity(ctx, "google", "a")
	require.NoError(t, err)
	require.False(t, found)
	require.ErrorIs(t, repo.Delete(ctx, a.ID), domain.ErrNotFound)
	require.ErrorIs(t, repo.Update(ctx, a), domain.ErrNotFound)
}
