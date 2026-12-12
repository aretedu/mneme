package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-admin/internal/journal/adapter/out/postgres"
	"github.com/aretedu/mneme-admin/internal/journal/domain"
	"github.com/aretedu/mneme-admin/internal/journal/usecase"
	"github.com/aretedu/mneme-kit/pgtest"
)

func TestJournalRoundTrip(t *testing.T) {
	repo := postgres.NewRepository(pgtest.New(t, "MNEME_ADMIN_TEST_DATABASE_URL", "admin", "migrations"))
	now := time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC)
	svc := usecase.NewService(repo, func() time.Time { return now })
	ctx := context.Background()
	admin, target := uuid.NewV7(), uuid.NewV7()

	ok, err := svc.Begin(ctx, domain.Action{
		AdminID: admin, TargetUserID: target, TargetName: "Олена", Action: "block", Reason: "спам",
	})
	require.NoError(t, err)
	svc.Finish(ctx, ok.ID, nil)

	now = now.Add(time.Minute)
	failed, err := svc.Begin(ctx, domain.Action{
		AdminID: admin, TargetUserID: target, Action: "delete_deck", Reason: "порушення",
		Payload: map[string]any{"deckId": "x"},
	})
	require.NoError(t, err)
	svc.Finish(ctx, failed.ID, errors.New("deck not found"))

	require.ErrorIs(t, repo.FinishAction(ctx, failed.ID, domain.OK, "", now), domain.ErrNotFound)

	actions, err := svc.Actions(ctx, target)
	require.NoError(t, err)
	require.Len(t, actions, 2)
	assert.Equal(t, "delete_deck", actions[0].Action)
	assert.Equal(t, domain.Failed, actions[0].Outcome)
	assert.Equal(t, "deck not found", actions[0].Error)
	assert.Equal(t, "x", actions[0].Payload["deckId"])
	assert.Equal(t, domain.OK, actions[1].Outcome)
	assert.Equal(t, "Олена", actions[1].TargetName)
	require.NotNil(t, actions[1].FinishedAt)

	svc.View(ctx, admin, target, "overview")
	views, err := svc.Views(ctx, target)
	require.NoError(t, err)
	require.Len(t, views, 1)
	assert.Equal(t, "overview", views[0].Section)

	n, err := repo.DeleteViewsBefore(ctx, now.Add(time.Hour))
	require.NoError(t, err)
	assert.Equal(t, 1, n)

	others, err := svc.Actions(ctx, uuid.NewV7())
	require.NoError(t, err)
	assert.Empty(t, others)
}
