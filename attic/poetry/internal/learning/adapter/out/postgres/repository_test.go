package postgres_test

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-kit/pgtest"
	"github.com/aretedu/mneme-poetry/internal/learning/adapter/out/postgres"
	"github.com/aretedu/mneme-poetry/internal/learning/domain"
	"github.com/aretedu/mneme-poetry/internal/learning/usecase"
)

func TestLearningRepository(t *testing.T) {
	repo := postgres.NewRepository(pgtest.New(t, "MNEME_POETRY_TEST_DATABASE_URL", "learning", "migrations"))
	ctx := context.Background()
	owner, poem := uuid.NewV7(), uuid.NewV7()
	now := time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)
	stanza := domain.Stanza{Index: 0, Key: "a"}

	answer := func(key string) error {
		_, err := repo.Answer(ctx, owner, poem, key, func(p *domain.Progress) (usecase.Answer, error) {
			stage := p.Mode()
			if err := p.Answer(domain.GradeGood, stanza, now); err != nil {
				return usecase.Answer{}, err
			}

			return usecase.Answer{Grade: domain.GradeGood, Stage: stage, AnsweredAt: now}, nil
		})

		return err
	}
	require.NoError(t, answer("a"))
	require.NoError(t, answer("a"))
	require.NoError(t, answer("b"))

	rows, err := repo.ListPoem(ctx, owner, poem)
	require.NoError(t, err)
	require.Len(t, rows, 2)

	stages := map[string]domain.Stage{}
	for _, r := range rows {
		stages[r.StanzaKey] = r.Stage
	}

	require.Equal(t, domain.StageFade2, stages["a"])
	require.Equal(t, domain.StageFade1, stages["b"])

	_, err = repo.Answer(ctx, owner, poem, "a", func(*domain.Progress) (usecase.Answer, error) { return usecase.Answer{}, domain.ErrStale })
	require.ErrorIs(t, err, domain.ErrStale)

	n, err := repo.DeleteStale(ctx, owner, poem, []string{"a"})
	require.NoError(t, err)
	require.Equal(t, 1, n)
	all, err := repo.ListUser(ctx, owner)
	require.NoError(t, err)
	require.Len(t, all, 1)

	n, err = repo.DeletePoem(ctx, owner, poem)
	require.NoError(t, err)
	require.Equal(t, 1, n)
	n, err = repo.DeleteUser(ctx, owner)
	require.NoError(t, err)
	require.Zero(t, n)
}
