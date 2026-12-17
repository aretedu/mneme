package rest_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/assistant/concierge/adapter/in/rest"
	"github.com/aretedu/mneme/internal/assistant/concierge/domain"
	"github.com/aretedu/mneme/internal/assistant/concierge/replies"
	"github.com/aretedu/mneme/internal/assistant/concierge/usecase"
	"github.com/aretedu/mneme/kit/auth"
)

var (
	owner = uuid.NewV7()
	at    = time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)
)

type repo struct {
	usecase.Repository

	conversations map[uuid.UUID]domain.Conversation
	messages      []domain.Message
}

func (r *repo) owned(userID, id uuid.UUID) (domain.Conversation, error) {
	c, ok := r.conversations[id]
	if !ok || c.UserID != userID {
		return domain.Conversation{}, domain.ErrNotFound
	}

	return c, nil
}

func (r *repo) GetConversation(_ context.Context, userID, id uuid.UUID) (domain.Conversation, error) {
	return r.owned(userID, id)
}

func (r *repo) EmptyConversation(context.Context, uuid.UUID) (domain.Conversation, error) {
	return domain.Conversation{}, domain.ErrNotFound
}

func (r *repo) CountConversations(context.Context, uuid.UUID) (int, error) {
	return len(r.conversations), nil
}

func (r *repo) InsertConversation(_ context.Context, c domain.Conversation) error {
	r.conversations[c.ID] = c

	return nil
}

func (r *repo) RenameConversation(_ context.Context, userID, id uuid.UUID, title string) error {
	c, err := r.owned(userID, id)
	if err != nil {
		return err
	}

	c.Title = title
	r.conversations[id] = c

	return nil
}

func (r *repo) DeleteConversation(_ context.Context, userID, id uuid.UUID) error {
	if _, err := r.owned(userID, id); err != nil {
		return err
	}

	delete(r.conversations, id)

	return nil
}

func (r *repo) UserConversations(_ context.Context, userID uuid.UUID, _ int) ([]domain.ConversationSummary, error) {
	out := []domain.ConversationSummary{}

	for _, c := range r.conversations {
		if c.UserID == userID {
			out = append(out, domain.ConversationSummary{ID: c.ID, Title: c.Title, UpdatedAt: c.UpdatedAt})
		}
	}

	return out, nil
}

func (r *repo) RecentMessages(_ context.Context, conversationID uuid.UUID, _ int) ([]domain.Message, error) {
	var out []domain.Message

	for _, m := range r.messages {
		if m.ConversationID == conversationID {
			out = append(out, m)
		}
	}

	return out, nil
}

func newMux(t *testing.T) (*http.ServeMux, *repo) {
	t.Helper()
	book, err := replies.Ukrainian()
	require.NoError(t, err)

	r := &repo{conversations: map[uuid.UUID]domain.Conversation{}}
	svc := usecase.NewService(r, nil, nil, nil, book, func() time.Time { return at }, uuid.NewV7, usecase.Settings{})
	mux := http.NewServeMux()
	rest.NewHandler(svc, 1<<16).Routes(mux)

	return mux, r
}

func do(mux http.Handler, method, path, body string, userID *uuid.UUID) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(context.Background(), method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	if userID != nil {
		req = req.WithContext(auth.WithUserID(req.Context(), *userID))
	}

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	return rec
}

func TestConversationRoutesNeedAUser(t *testing.T) {
	mux, _ := newMux(t)
	rec := do(mux, http.MethodGet, "/api/assistant/chat/conversations", "", nil)
	require.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestCreateAndListConversations(t *testing.T) {
	mux, r := newMux(t)

	rec := do(mux, http.MethodPost, "/api/assistant/chat/conversations", "", &owner)
	require.Equal(t, http.StatusCreated, rec.Code)
	require.Len(t, r.conversations, 1)

	var id uuid.UUID
	for k := range r.conversations {
		id = k
	}

	require.JSONEq(t, `{"id":"`+id.String()+`","title":"","updatedAt":"2026-12-17T09:00:00Z"}`, rec.Body.String())

	rec = do(mux, http.MethodGet, "/api/assistant/chat/conversations", "", &owner)
	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, `{"conversations":[{"id":"`+id.String()+`","title":"","updatedAt":"2026-12-17T09:00:00Z"}]}`, rec.Body.String())
}

func TestRenameConversation(t *testing.T) {
	mux, r := newMux(t)
	id := uuid.NewV7()
	r.conversations[id] = domain.Conversation{ID: id, UserID: owner, Title: "старе", UpdatedAt: at}
	path := "/api/assistant/chat/conversations/" + id.String()

	rec := do(mux, http.MethodPatch, path, `{"title":" Птахи "}`, &owner)
	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, `{"id":"`+id.String()+`","title":"Птахи","updatedAt":"2026-12-17T09:00:00Z"}`, rec.Body.String())

	rec = do(mux, http.MethodPatch, path, `{"title":""}`, &owner)
	require.Equal(t, http.StatusUnprocessableEntity, rec.Code)

	rec = do(mux, http.MethodPatch, path, `{"title":"x","extra":1}`, &owner)
	require.Equal(t, http.StatusBadRequest, rec.Code)

	stranger := uuid.NewV7()
	rec = do(mux, http.MethodPatch, path, `{"title":"чуже"}`, &stranger)
	require.Equal(t, http.StatusNotFound, rec.Code)
	require.Equal(t, "Птахи", r.conversations[id].Title)
}

func TestDeleteConversation(t *testing.T) {
	mux, r := newMux(t)
	id := uuid.NewV7()
	r.conversations[id] = domain.Conversation{ID: id, UserID: owner}
	path := "/api/assistant/chat/conversations/" + id.String()

	stranger := uuid.NewV7()
	require.Equal(t, http.StatusNotFound, do(mux, http.MethodDelete, path, "", &stranger).Code)
	require.Equal(t, http.StatusNoContent, do(mux, http.MethodDelete, path, "", &owner).Code)
	require.Empty(t, r.conversations)
	require.Equal(t, http.StatusNotFound, do(mux, http.MethodDelete, path, "", &owner).Code)
	require.Equal(t, http.StatusNotFound, do(mux, http.MethodDelete, "/api/assistant/chat/conversations/nope", "", &owner).Code)
}

func TestConversationMessages(t *testing.T) {
	mux, r := newMux(t)
	id := uuid.NewV7()
	r.conversations[id] = domain.Conversation{ID: id, UserID: owner}
	msg := domain.Message{ID: uuid.NewV7(), ConversationID: id, UserID: owner, Role: domain.RoleUser, Text: "привіт", CreatedAt: at}
	r.messages = append(r.messages, msg, domain.Message{ID: uuid.NewV7(), ConversationID: uuid.NewV7(), UserID: owner, Text: "інша"})
	path := "/api/assistant/chat/conversations/" + id.String() + "/messages"

	rec := do(mux, http.MethodGet, path, "", &owner)
	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, `{"messages":[{"id":"`+msg.ID.String()+`","role":"user","text":"привіт","createdAt":"2026-12-17T09:00:00Z"}]}`, rec.Body.String())

	stranger := uuid.NewV7()
	require.Equal(t, http.StatusNotFound, do(mux, http.MethodGet, path, "", &stranger).Code)
}
