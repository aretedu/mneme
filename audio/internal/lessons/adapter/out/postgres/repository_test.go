package postgres_test

import (
	"context"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-audio/internal/lessons/adapter/out/postgres"
	"github.com/aretedu/mneme-audio/internal/lessons/domain"
	"github.com/aretedu/mneme-kit/pgtest"
)

const testDatabaseURLEnv = "MNEME_AUDIO_TEST_DATABASE_URL"

var base = time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC)

func TestJobLifecycle(t *testing.T) {
	repo := postgres.NewRepository(pgtest.New(t, testDatabaseURLEnv, "audio", "migrations"))
	ctx := context.Background()
	owner, deck := uuid.NewV7(), uuid.NewV7()
	script, err := domain.Script{Title: "Урок", Order: domain.OrderShuffle, Seed: 42, Cards: []uuid.UUID{uuid.NewV7(), uuid.NewV7()}}.Normalize(100)
	require.NoError(t, err)
	lesson := domain.NewLesson(uuid.NewV7(), owner, deck, script, base)
	second := domain.NewLesson(uuid.NewV7(), owner, deck, script, base.Add(time.Second))
	require.NoError(t, repo.Insert(ctx, lesson))
	require.NoError(t, repo.Insert(ctx, second))

	active, err := repo.CountActive(ctx, owner)
	require.NoError(t, err)
	require.Equal(t, 2, active)

	claimed, ok, err := repo.Claim(ctx, base.Add(time.Minute))
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, lesson.ID, claimed.ID)
	require.Equal(t, domain.StatusRunning, claimed.Status)
	require.Equal(t, script, *claimed.Script)
	require.Empty(t, claimed.Cards)

	require.NoError(t, repo.Progress(ctx, lesson.ID, 40, base.Add(2*time.Minute)))
	n, err := repo.Requeue(ctx, base.Add(3*time.Minute))
	require.NoError(t, err)
	require.Equal(t, 1, n)

	claimed, ok, err = repo.Claim(ctx, base.Add(4*time.Minute))
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, lesson.ID, claimed.ID)
	fileID := uuid.NewV7()
	claimed.Status, claimed.Progress, claimed.FileID, claimed.DurationMs, claimed.Title = domain.StatusDone, 100, &fileID, 9000, "Тварини"
	claimed.Cards = []domain.LessonCard{{ID: script.Cards[1], Front: "dog"}, {ID: script.Cards[0], Front: "cat"}}
	require.NoError(t, repo.Finish(ctx, claimed, base.Add(5*time.Minute)))

	got, err := repo.Get(ctx, owner, lesson.ID)
	require.NoError(t, err)
	require.Equal(t, domain.StatusDone, got.Status)
	require.Equal(t, "Тварини", got.Title)
	require.Equal(t, &fileID, got.FileID)
	require.Equal(t, claimed.Cards, got.Cards)
	require.NotNil(t, got.FinishedAt)

	canceled, err := repo.Cancel(ctx, owner, second.ID, base.Add(6*time.Minute))
	require.NoError(t, err)
	require.True(t, canceled)
	_, ok, err = repo.Claim(ctx, base.Add(7*time.Minute))
	require.NoError(t, err)
	require.False(t, ok)

	released, err := repo.ReleaseFiles(ctx, owner, []uuid.UUID{fileID}, base.Add(8*time.Minute))
	require.NoError(t, err)
	require.Equal(t, 1, released)
	list, err := repo.List(ctx, owner, 10)
	require.NoError(t, err)
	require.Len(t, list, 2)
	require.Equal(t, second.ID, list[0].ID)
	require.Nil(t, list[1].FileID)

	deleted, err := repo.Delete(ctx, owner, lesson.ID)
	require.NoError(t, err)
	require.True(t, deleted)
	_, err = repo.Get(ctx, owner, lesson.ID)
	require.ErrorIs(t, err, domain.ErrNotFound)
	gone, err := repo.DeleteOwner(ctx, owner)
	require.NoError(t, err)
	require.Equal(t, 1, gone)
}

func TestClaimHandsEachJobToOneWorker(t *testing.T) {
	repo := postgres.NewRepository(pgtest.New(t, testDatabaseURLEnv, "audio", "migrations"))
	ctx := context.Background()
	script, err := domain.Script{Title: "Урок"}.Normalize(100)
	require.NoError(t, err)

	for i := range 10 {
		require.NoError(t, repo.Insert(ctx, domain.NewLesson(uuid.NewV7(), uuid.NewV7(), uuid.NewV7(), script, base.Add(time.Duration(i)*time.Second))))
	}

	var mu sync.Mutex
	seen := map[uuid.UUID]int{}

	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() {
			for {
				job, ok, err := repo.Claim(ctx, base)
				if err != nil || !ok {
					return
				}

				mu.Lock()
				seen[job.ID]++
				mu.Unlock()
			}
		})
	}

	wg.Wait()
	require.Len(t, seen, 10)

	for _, n := range seen {
		require.Equal(t, 1, n)
	}
}
