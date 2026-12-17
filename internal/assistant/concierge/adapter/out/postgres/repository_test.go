package postgres_test

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/assistant/concierge/adapter/out/postgres"
	"github.com/aretedu/mneme/internal/assistant/concierge/domain"
	"github.com/aretedu/mneme/kit/pgtest"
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
	got, err := repo.GetConversation(ctx, user, conv.ID)
	require.NoError(t, err)
	require.Equal(t, domain.AwaitingClarify, got.Awaiting)
	_, err = repo.GetConversation(ctx, other, conv.ID)
	require.ErrorIs(t, err, domain.ErrNotFound)
	empty, err := repo.EmptyConversation(ctx, user)
	require.NoError(t, err)
	require.Equal(t, conv.ID, empty.ID)

	var ids []uuid.UUID

	for i, text := range []string{"перше", "друге", "третє"} {
		m := domain.Message{ID: uuid.NewV7(), ConversationID: conv.ID, UserID: user, Role: domain.RoleUser, Text: text, CreatedAt: now.Add(time.Duration(i) * time.Second)}
		require.NoError(t, repo.InsertMessage(ctx, m))
		ids = append(ids, m.ID)
	}

	_, err = repo.EmptyConversation(ctx, user)
	require.ErrorIs(t, err, domain.ErrNotFound)

	require.NoError(t, repo.TitleConversation(ctx, user, conv.ID, "перше"))
	require.NoError(t, repo.TitleConversation(ctx, user, conv.ID, "друге"))
	got, err = repo.GetConversation(ctx, user, conv.ID)
	require.NoError(t, err)
	require.Equal(t, "перше", got.Title)
	require.ErrorIs(t, repo.RenameConversation(ctx, other, conv.ID, "чуже"), domain.ErrNotFound)
	require.NoError(t, repo.RenameConversation(ctx, user, conv.ID, "Слова"))
	conv.UpdatedAt = now.Add(2 * time.Minute)
	require.NoError(t, repo.UpdateConversation(ctx, conv))
	got, err = repo.GetConversation(ctx, user, conv.ID)
	require.NoError(t, err)
	require.Equal(t, "Слова", got.Title)

	recent, err := repo.RecentMessages(ctx, conv.ID, 2)
	require.NoError(t, err)
	require.Equal(t, []string{"друге", "третє"}, []string{recent[0].Text, recent[1].Text})

	require.NoError(t, repo.InsertClassification(ctx, domain.Classification{
		MessageID: ids[0], UserID: user, CreatedAt: now,
		Scores:   domain.Scores{Classifier: "jev", Model: "jev-1.14.0", Route: map[domain.Route]float64{domain.RouteUIBug: 0.9}, Tone: domain.ToneAngry, AboutMneme: 0.9, HasTarget: 0.5, Injection: 0.1, Severity: 2.2, Latency: 120 * time.Millisecond},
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

	live := action
	live.ID, live.Kind, live.CreatedAt = uuid.NewV7(), domain.ActionDeleteDeck, now.Add(time.Second)
	require.NoError(t, repo.InsertPendingAction(ctx, live))
	found, err := repo.LivePendingAction(ctx, user, conv.ID, now.Add(time.Minute))
	require.NoError(t, err)
	require.Equal(t, live.ID, found.ID)
	_, err = repo.LivePendingAction(ctx, user, conv.ID, now.Add(time.Hour))
	require.ErrorIs(t, err, domain.ErrNotFound)
	_, err = repo.LivePendingAction(ctx, other, conv.ID, now.Add(time.Minute))
	require.ErrorIs(t, err, domain.ErrNotFound)

	wish := domain.Report{
		ID: uuid.NewV7(), UserID: other, Kind: domain.ReportFeedback, Status: domain.StatusNew, Title: "Темна тема", Summary: "Хоче темну тему",
		Context: domain.ReportContext{Route: domain.RouteFeedback, Severity: 0.4, DuplicateOf: &rep.ID}, CreatedAt: now, UpdatedAt: now,
	}
	require.NoError(t, repo.InsertReport(ctx, wish))
	open, err := repo.OpenReports(ctx, domain.ReportFeedback, now.Add(-time.Hour), 10)
	require.NoError(t, err)
	require.Len(t, open, 1)
	require.Equal(t, &rep.ID, open[0].Context.DuplicateOf)
	open, err = repo.OpenReports(ctx, domain.ReportUIBug, now.Add(-time.Hour), 10)
	require.NoError(t, err)
	require.Empty(t, open)
	open, err = repo.OpenReports(ctx, domain.ReportFeedback, now.Add(time.Hour), 10)
	require.NoError(t, err)
	require.Empty(t, open)

	old := domain.Conversation{ID: uuid.NewV7(), UserID: other, CreatedAt: now.Add(-100 * 24 * time.Hour), UpdatedAt: now.Add(-100 * 24 * time.Hour)}
	require.NoError(t, repo.InsertConversation(ctx, old))
	removed, err := repo.DeleteConversationsBefore(ctx, now.Add(-90*24*time.Hour))
	require.NoError(t, err)
	require.Equal(t, 1, removed)

	second := domain.Conversation{ID: uuid.NewV7(), UserID: user, CreatedAt: now, UpdatedAt: now.Add(time.Hour)}
	require.NoError(t, repo.InsertConversation(ctx, second))
	require.NoError(t, repo.InsertMessage(ctx, domain.Message{ID: uuid.NewV7(), ConversationID: second.ID, UserID: user, Role: domain.RoleUser, Text: "x", CreatedAt: now}))
	count, err := repo.CountConversations(ctx, user)
	require.NoError(t, err)
	require.Equal(t, 2, count)
	summaries, err := repo.UserConversations(ctx, user, 10)
	require.NoError(t, err)
	require.Equal(t, []uuid.UUID{second.ID, conv.ID}, []uuid.UUID{summaries[0].ID, summaries[1].ID})
	require.Equal(t, "Слова", summaries[1].Title)
	require.ErrorIs(t, repo.DeleteConversation(ctx, other, second.ID), domain.ErrNotFound)
	require.NoError(t, repo.DeleteConversation(ctx, user, second.ID))
	require.ErrorIs(t, repo.DeleteConversation(ctx, user, second.ID), domain.ErrNotFound)
	left, err := repo.UserMessages(ctx, user, &second.ID, now.Add(time.Hour), 10)
	require.NoError(t, err)
	require.Empty(t, left)

	deleted, err := repo.DeleteUserData(ctx, user)
	require.NoError(t, err)
	require.Equal(t, 2, deleted)
	_, err = repo.GetConversation(ctx, user, conv.ID)
	require.ErrorIs(t, err, domain.ErrNotFound)
	again, err := repo.DeleteUserData(ctx, user)
	require.NoError(t, err)
	require.Zero(t, again)
}
