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

	"github.com/dev/anki/internal/review/adapter/out/postgres"
	"github.com/dev/anki/internal/review/domain"
)

const testDatabaseURLEnv = "ANKI_REVIEW_TEST_DATABASE_URL"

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

	schema := "review_test_" + strings.ReplaceAll(uuid.NewV7().String(), "-", "")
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

func answered(t *testing.T, userID, cardID uuid.UUID, grade domain.Grade, at time.Time) domain.State {
	t.Helper()

	state := domain.NewState(userID, cardID)
	require.NoError(t, state.Answer(grade, at))
	return state
}

func TestRepositorySaveFindAndOverwrite(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	cardID := uuid.NewV7()

	_, ok, err := repo.Find(ctx, owner, cardID)
	require.NoError(t, err)
	require.False(t, ok)

	state := answered(t, owner, cardID, domain.GradeGood, base)
	require.NoError(t, repo.Save(ctx, state))

	got, ok, err := repo.Find(ctx, owner, cardID)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, state, got)

	require.NoError(t, state.Answer(domain.GradeAgain, base.Add(24*time.Hour)))
	require.NoError(t, repo.Save(ctx, state))

	got, ok, err = repo.Find(ctx, owner, cardID)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, state, got)
}

func TestRepositoryListAndDeleteByCards(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	stranger := uuid.NewV7()
	first := answered(t, owner, uuid.NewV7(), domain.GradeGood, base)
	second := answered(t, owner, uuid.NewV7(), domain.GradeHard, base)
	untouched := answered(t, owner, uuid.NewV7(), domain.GradeEasy, base)
	foreign := answered(t, stranger, first.CardID, domain.GradeGood, base)
	for _, state := range []domain.State{first, second, untouched, foreign} {
		require.NoError(t, repo.Save(ctx, state))
	}

	got, err := repo.ListByCards(ctx, owner, []uuid.UUID{first.CardID, second.CardID, uuid.NewV7()})
	require.NoError(t, err)
	require.ElementsMatch(t, []domain.State{first, second}, got)

	empty, err := repo.ListByCards(ctx, owner, []uuid.UUID{})
	require.NoError(t, err)
	require.NotNil(t, empty)
	require.Empty(t, empty)

	require.NoError(t, repo.DeleteByCards(ctx, owner, []uuid.UUID{first.CardID, second.CardID}))

	got, err = repo.ListByCards(ctx, owner, []uuid.UUID{first.CardID, second.CardID, untouched.CardID})
	require.NoError(t, err)
	require.Equal(t, []domain.State{untouched}, got)

	kept, ok, err := repo.Find(ctx, stranger, foreign.CardID)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, foreign, kept)
}

func TestSchemaEnforcesStateRules(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	state := answered(t, owner, uuid.NewV7(), domain.GradeGood, base)
	state.Ease = 1.0

	require.Error(t, repo.Save(ctx, state))
}
