package usecase_test

import (
	"context"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/assistant/concierge/domain"
	"github.com/aretedu/mneme/internal/assistant/concierge/usecase"
)

func small() domain.Scores {
	return route(domain.RouteNoise, 0.95, domain.ToneNeutral, 0.05, 0.05)
}

func TestFirstMessageTitlesTheConversation(t *testing.T) {
	e := setup(t, nil, small(), small())
	first := chat(t, e, "привіт,   як справи?")
	require.Equal(t, "привіт, як справи?", first.Title)

	second := chat(t, e, "а тепер щось інше")
	require.Equal(t, first.ConversationID, second.ConversationID)
	require.Equal(t, "привіт, як справи?", second.Title)
}

func TestConversationsStayApart(t *testing.T) {
	e := setup(t, nil, small(), small(), small())
	ctx := context.Background()
	a := chat(t, e, "перша розмова")

	b, err := e.svc.Chat(ctx, user, usecase.ChatInput{Text: "друга розмова"})
	require.NoError(t, err)
	require.NotEqual(t, a.ConversationID, b.ConversationID)

	_, err = e.svc.Chat(ctx, user, usecase.ChatInput{ConversationID: &a.ConversationID, Text: "знову перша"})
	require.NoError(t, err)

	ms, err := e.svc.Messages(ctx, user, a.ConversationID)
	require.NoError(t, err)
	require.Len(t, ms, 4)
	require.Equal(t, "перша розмова", ms[0].Text)
	require.Equal(t, "знову перша", ms[2].Text)

	list, err := e.svc.Conversations(ctx, user)
	require.NoError(t, err)
	require.Len(t, list, 2)
	require.Equal(t, a.ConversationID, list[0].ID)
	require.Equal(t, "друга розмова", list[1].Title)
}

func TestSendingToAMissingConversationIsNotFound(t *testing.T) {
	e := setup(t, nil, small())
	ctx := context.Background()
	a := chat(t, e, "моя розмова")

	_, err := e.svc.Chat(ctx, uuid.NewV7(), usecase.ChatInput{ConversationID: &a.ConversationID, Text: "чужа"})
	require.ErrorIs(t, err, domain.ErrNotFound)

	_, err = e.svc.Messages(ctx, uuid.NewV7(), a.ConversationID)
	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestCreateReusesAnEmptyConversation(t *testing.T) {
	e := setup(t, nil, small())
	ctx := context.Background()

	first, err := e.svc.CreateConversation(ctx, user)
	require.NoError(t, err)
	require.Empty(t, first.Title)

	again, err := e.svc.CreateConversation(ctx, user)
	require.NoError(t, err)
	require.Equal(t, first.ID, again.ID)
	require.True(t, again.UpdatedAt.After(first.UpdatedAt))

	out, err := e.svc.Chat(ctx, user, usecase.ChatInput{ConversationID: &first.ID, Text: "зроби набір"})
	require.NoError(t, err)
	require.Equal(t, first.ID, out.ConversationID)

	fresh, err := e.svc.CreateConversation(ctx, user)
	require.NoError(t, err)
	require.NotEqual(t, first.ID, fresh.ID)
}

func TestCreateIsCapped(t *testing.T) {
	e := setup(t, nil)
	ctx := context.Background()

	for range usecase.MaxConversations {
		c := domain.Conversation{ID: uuid.NewV7(), UserID: user, Title: "x"}
		require.NoError(t, e.repo.InsertConversation(ctx, c))
		require.NoError(t, e.repo.InsertMessage(ctx, domain.Message{ID: uuid.NewV7(), ConversationID: c.ID, UserID: user, Role: domain.RoleUser, Text: "x"}))
	}

	_, err := e.svc.CreateConversation(ctx, user)

	var v *domain.ValidationError
	require.ErrorAs(t, err, &v)
}

func TestRenameAndDelete(t *testing.T) {
	e := setup(t, nil, small())
	ctx := context.Background()
	a := chat(t, e, "привіт")

	renamed, err := e.svc.RenameConversation(ctx, user, a.ConversationID, "  Мої  птахи ")
	require.NoError(t, err)
	require.Equal(t, "Мої птахи", renamed.Title)

	_, err = e.svc.RenameConversation(ctx, user, a.ConversationID, " ")

	var v *domain.ValidationError
	require.ErrorAs(t, err, &v)

	_, err = e.svc.RenameConversation(ctx, uuid.NewV7(), a.ConversationID, "чуже")
	require.ErrorIs(t, err, domain.ErrNotFound)

	require.ErrorIs(t, e.svc.DeleteConversation(ctx, uuid.NewV7(), a.ConversationID), domain.ErrNotFound)
	require.NoError(t, e.svc.DeleteConversation(ctx, user, a.ConversationID))

	list, err := e.svc.Conversations(ctx, user)
	require.NoError(t, err)
	require.Empty(t, list)
	require.Empty(t, e.repo.messages)
}
