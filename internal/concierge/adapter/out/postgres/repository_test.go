package postgres_test

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-assistant/internal/concierge/adapter/out/postgres"
	"github.com/aretedu/mneme-assistant/internal/concierge/domain"
	"github.com/aretedu/mneme-kit/pgtest"
)

func TestConciergeRepository(t *testing.T) {
	repo := postgres.NewRepository(pgtest.New(t, "MNEME_ASSISTANT_TEST_DATABASE_URL", "concierge", "migrations"))
	ctx := context.Background()
	user, other := uuid.NewV7(), uuid.NewV7()
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

	conv := domain.Conversation{ID: uuid.NewV7(), UserID: user, CreatedAt: now, UpdatedAt: now}
	require.NoError(t, repo.InsertConversation(ctx, conv))
	conv.Awaiting, conv.PendingText, conv.UpdatedAt = domain.AwaitingClarify, "не працює", now.Add(time.Minute)
	require.NoError(t, repo.UpdateConversation(ctx, conv))
	got, err := repo.LatestConversation(ctx, user, now)
	require.NoError(t, err)
	require.Equal(t, domain.AwaitingClarify, got.Awaiting)
	_, err = repo.GetConversation(ctx, other, conv.ID)
	require.ErrorIs(t, err, domain.ErrNotFound)
	_, err = repo.LatestConversation(ctx, user, now.Add(time.Hour))
	require.ErrorIs(t, err, domain.ErrNotFound)

	var ids []uuid.UUID
	for i, text := range []string{"перше", "друге", "третє"} {
		m := domain.Message{ID: uuid.NewV7(), ConversationID: conv.ID, UserID: user, Role: domain.RoleUser, Text: text, CreatedAt: now.Add(time.Duration(i) * time.Second)}
		require.NoError(t, repo.InsertMessage(ctx, m))
		ids = append(ids, m.ID)
	}
	recent, err := repo.RecentMessages(ctx, conv.ID, 2)
	require.NoError(t, err)
	require.Equal(t, []string{"друге", "третє"}, []string{recent[0].Text, recent[1].Text})
	n, err := repo.CountUserMessagesSince(ctx, user, now.Add(time.Second))
	require.NoError(t, err)
	require.Equal(t, 2, n)

	require.NoError(t, repo.InsertClassification(ctx, domain.Classification{
		MessageID: ids[0], UserID: user, CreatedAt: now,
		Scores:   domain.Scores{Classifier: "jev", Model: "jev-1.14.0", Route: map[domain.Route]float64{domain.RouteUIBug: 0.9}, Tone: domain.ToneAngry, AboutMneme: 0.9, HasTarget: 0.5, Latency: 120 * time.Millisecond},
		Decision: domain.Decision{Route: domain.RouteUIBug, Reason: "confident"},
	}))

	convID := conv.ID
	rep := domain.Report{
		ID: uuid.NewV7(), UserID: user, ConversationID: &convID, Kind: domain.ReportUIBug, Status: domain.StatusNew, Title: "Кнопка", Summary: "Не працює",
		Context:   domain.ReportContext{Route: domain.RouteUIBug, Tone: domain.ToneAngry, Page: domain.Page{Route: "/decks"}, ClientErrors: []domain.ClientError{{Method: "GET", Path: "/api/decks", Status: 500}}},
		CreatedAt: now, UpdatedAt: now,
	}
	require.NoError(t, repo.InsertReport(ctx, rep))
	list, err := repo.ListReports(ctx, domain.StatusNew, 10)
	require.NoError(t, err)
	require.Len(t, list, 1)
	require.Equal(t, 500, list[0].Context.ClientErrors[0].Status)
	require.NoError(t, repo.UpdateReportStatus(ctx, rep.ID, domain.StatusFixed, now))
	list, err = repo.ListReports(ctx, domain.StatusNew, 10)
	require.NoError(t, err)
	require.Empty(t, list)
	list, err = repo.ListReports(ctx, "", 10)
	require.NoError(t, err)
	require.Len(t, list, 1)
	require.ErrorIs(t, repo.UpdateReportStatus(ctx, uuid.NewV7(), domain.StatusSeen, now), domain.ErrNotFound)

	action := domain.PendingAction{ID: uuid.NewV7(), UserID: user, ConversationID: conv.ID, Kind: domain.ActionDeleteCards, DeckID: "d1", DeckName: "Слова", CardIDs: []string{"c1"}, Questions: []string{"cat"}, ExpiresAt: now.Add(10 * time.Minute), CreatedAt: now}
	require.NoError(t, repo.InsertPendingAction(ctx, action))
	_, err = repo.TakePendingAction(ctx, other, action.ID)
	require.ErrorIs(t, err, domain.ErrNotFound)
	taken, err := repo.TakePendingAction(ctx, user, action.ID)
	require.NoError(t, err)
	require.Equal(t, []string{"c1"}, taken.CardIDs)
	_, err = repo.TakePendingAction(ctx, user, action.ID)
	require.ErrorIs(t, err, domain.ErrNotFound)

	old := domain.Conversation{ID: uuid.NewV7(), UserID: other, CreatedAt: now.Add(-100 * 24 * time.Hour), UpdatedAt: now.Add(-100 * 24 * time.Hour)}
	require.NoError(t, repo.InsertConversation(ctx, old))
	removed, err := repo.DeleteConversationsBefore(ctx, now.Add(-90*24*time.Hour))
	require.NoError(t, err)
	require.Equal(t, 1, removed)

	deleted, err := repo.DeleteUserData(ctx, user)
	require.NoError(t, err)
	require.Equal(t, 2, deleted)
	n, err = repo.CountUserMessagesSince(ctx, user, now.Add(-time.Hour))
	require.NoError(t, err)
	require.Zero(t, n)
	again, err := repo.DeleteUserData(ctx, user)
	require.NoError(t, err)
	require.Zero(t, again)
}
