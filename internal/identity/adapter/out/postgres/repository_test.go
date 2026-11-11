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

	"github.com/aretedu/mneme-users/internal/identity/adapter/out/postgres"
	"github.com/aretedu/mneme-users/internal/identity/domain"
)

const testDatabaseURLEnv = "MNEME_IDENTITY_TEST_DATABASE_URL"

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

	schema := "identity_test_" + strings.ReplaceAll(uuid.NewV7().String(), "-", "")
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

func TestRepositoryLoginAttemptIsSingleUse(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	attempt := domain.LoginAttempt{State: "s", Nonce: "n", Verifier: "v", ReturnTo: "/decks", ExpiresAt: base.Add(time.Minute)}
	require.NoError(t, repo.SaveAttempt(ctx, attempt))

	got, err := repo.TakeAttempt(ctx, "s")
	require.NoError(t, err)
	require.Equal(t, attempt, got)

	_, err = repo.TakeAttempt(ctx, "s")
	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestRepositorySessions(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	user := uuid.NewV7()
	s := domain.Session{TokenHash: domain.HashToken("a"), UserID: user, CreatedAt: base, ExpiresAt: base.Add(time.Hour), LastSeenAt: base}
	other := domain.Session{TokenHash: domain.HashToken("b"), UserID: user, CreatedAt: base, ExpiresAt: base.Add(time.Hour), LastSeenAt: base}
	require.NoError(t, repo.CreateSession(ctx, s))
	require.NoError(t, repo.CreateSession(ctx, other))

	got, err := repo.FindSession(ctx, s.TokenHash)
	require.NoError(t, err)
	require.Equal(t, s, got)

	require.NoError(t, repo.TouchSession(ctx, s.TokenHash, base.Add(time.Minute), base.Add(2*time.Hour)))
	got, err = repo.FindSession(ctx, s.TokenHash)
	require.NoError(t, err)
	require.Equal(t, base.Add(2*time.Hour), got.ExpiresAt)

	require.NoError(t, repo.DeleteSession(ctx, s.TokenHash))
	require.ErrorIs(t, repo.DeleteSession(ctx, s.TokenHash), domain.ErrNotFound)
	require.ErrorIs(t, repo.TouchSession(ctx, s.TokenHash, base, base), domain.ErrNotFound)

	require.NoError(t, repo.DeleteUserSessions(ctx, user))
	_, err = repo.FindSession(ctx, other.TokenHash)
	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestRepositoryDeleteExpired(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	require.NoError(t, repo.SaveAttempt(ctx, domain.LoginAttempt{State: "old", Nonce: "n", Verifier: "v", ReturnTo: "/", ExpiresAt: base}))
	require.NoError(t, repo.SaveAttempt(ctx, domain.LoginAttempt{State: "new", Nonce: "n", Verifier: "v", ReturnTo: "/", ExpiresAt: base.Add(time.Hour)}))
	require.NoError(t, repo.CreateSession(ctx, domain.Session{TokenHash: domain.HashToken("old"), UserID: uuid.NewV7(), CreatedAt: base, ExpiresAt: base, LastSeenAt: base}))

	require.NoError(t, repo.DeleteExpired(ctx, base))

	_, err := repo.TakeAttempt(ctx, "old")
	require.ErrorIs(t, err, domain.ErrNotFound)
	_, err = repo.TakeAttempt(ctx, "new")
	require.NoError(t, err)
	_, err = repo.FindSession(ctx, domain.HashToken("old"))
	require.ErrorIs(t, err, domain.ErrNotFound)
}
