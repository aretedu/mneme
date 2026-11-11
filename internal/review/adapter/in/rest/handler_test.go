package rest_test

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/dev/anki/internal/platform/auth"
	"github.com/dev/anki/internal/review/adapter/in/rest"
	"github.com/dev/anki/internal/review/config"
	"github.com/dev/anki/internal/review/domain"
	"github.com/dev/anki/internal/review/usecase"
	"github.com/dev/anki/internal/review/usecase/mocks"
)

var (
	testTime = time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	testUser = uuid.New()
	testDeck = uuid.New()
)

func newMux(t *testing.T) (*http.ServeMux, *mocks.MockReview) {
	t.Helper()
	review := mocks.NewMockReview(t)
	mux := http.NewServeMux()
	rest.NewHandler(review, config.Config{MaxBodyBytes: 1024}).Routes(mux)
	return mux, review
}

func errorJSON(message string) string {
	return fmt.Sprintf(`{"error":%q}`, message)
}

func newRequest(method, path, body string) *http.Request {
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	return req
}

func do(mux http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := newRequest(method, path, body)
	req = req.WithContext(auth.WithUserID(req.Context(), testUser))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestQueue(t *testing.T) {
	mux, review := newMux(t)
	fresh := usecase.Card{ID: uuid.New(), DeckID: testDeck, Title: "Q1", Content: "A1"}
	due := usecase.Card{ID: uuid.New(), DeckID: testDeck, Title: "Q2", Content: "A2"}
	dueState := domain.NewState(testUser, due.ID)
	require.NoError(t, dueState.Answer(domain.GradeGood, testTime))
	review.EXPECT().Queue(mock.Anything, testUser, usecase.QueueQuery{DeckID: &testDeck, Limit: 5}).
		Return(usecase.Queue{
			Items: []usecase.Item{
				{Card: due, State: dueState},
				{Card: fresh, State: domain.NewState(testUser, fresh.ID)},
			},
			Due: 1,
			New: 3,
		}, nil).Once()

	rec := do(mux, http.MethodGet, "/api/review/queue?deckId="+testDeck.String()+"&limit=5", "")

	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, fmt.Sprintf(`{
		"due": 1,
		"new": 3,
		"cards": [
			{"id":%q,"deckId":%q,"title":"Q2","content":"A2","state":{
				"cardId":%q,"new":false,"ease":2.5,"intervalDays":1,"repetitions":1,"lapses":0,
				"dueAt":"2026-11-04T12:00:00Z","reviewedAt":"2026-11-03T12:00:00Z"}},
			{"id":%q,"deckId":%q,"title":"Q1","content":"A1","state":{
				"cardId":%q,"new":true,"ease":2.5,"intervalDays":0,"repetitions":0,"lapses":0,
				"dueAt":null,"reviewedAt":null}}
		]
	}`, due.ID, testDeck, due.ID, fresh.ID, testDeck, fresh.ID), rec.Body.String())
}

func TestQueueDefaults(t *testing.T) {
	mux, review := newMux(t)
	review.EXPECT().Queue(mock.Anything, testUser, usecase.QueueQuery{Limit: rest.DefaultQueueLimit}).
		Return(usecase.Queue{}, nil).Once()

	rec := do(mux, http.MethodGet, "/api/review/queue", "")

	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, `{"due":0,"new":0,"cards":[]}`, rec.Body.String())
}

func TestQueueRejectsInvalidParameters(t *testing.T) {
	tests := []struct {
		query   string
		message string
	}{
		{"deckId=nope", "invalid deck id"},
		{"deckId=" + uuid.Nil().String(), "invalid deck id"},
		{"limit=0", "limit must be between 1 and 100"},
		{"limit=101", "limit must be between 1 and 100"},
		{"limit=ten", "limit must be between 1 and 100"},
	}

	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			mux, _ := newMux(t)

			rec := do(mux, http.MethodGet, "/api/review/queue?"+tt.query, "")

			require.Equal(t, http.StatusBadRequest, rec.Code)
			require.JSONEq(t, errorJSON(tt.message), rec.Body.String())
		})
	}
}

func TestAnswer(t *testing.T) {
	mux, review := newMux(t)
	cardID := uuid.New()
	state := domain.NewState(testUser, cardID)
	require.NoError(t, state.Answer(domain.GradeEasy, testTime))
	review.EXPECT().Answer(mock.Anything, testUser, cardID, domain.GradeEasy).Return(state, nil).Once()

	rec := do(mux, http.MethodPost, "/api/review/cards/"+cardID.String(), `{"grade":"easy"}`)

	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, fmt.Sprintf(`{
		"cardId":%q,"new":false,"ease":2.65,"intervalDays":4,"repetitions":1,"lapses":0,
		"dueAt":"2026-11-07T12:00:00Z","reviewedAt":"2026-11-03T12:00:00Z"
	}`, cardID), rec.Body.String())
}

func TestAnswerRejectsUnknownGrade(t *testing.T) {
	mux, _ := newMux(t)

	rec := do(mux, http.MethodPost, "/api/review/cards/"+uuid.New().String(), `{"grade":"perfect"}`)

	require.Equal(t, http.StatusUnprocessableEntity, rec.Code)
	require.JSONEq(t, errorJSON("grade must be one of again, hard, good, easy"), rec.Body.String())
}

func TestAnswerInvalidCardIDIsNotFound(t *testing.T) {
	mux, _ := newMux(t)

	rec := do(mux, http.MethodPost, "/api/review/cards/nope", `{"grade":"good"}`)

	require.Equal(t, http.StatusNotFound, rec.Code)
	require.JSONEq(t, errorJSON("card not found"), rec.Body.String())
}

func TestAnswerErrorsAreMappedToStatuses(t *testing.T) {
	cardID := uuid.New()
	failures := []struct {
		name    string
		err     error
		status  int
		message string
	}{
		{"card not found", fmt.Errorf("get: %w", domain.ErrCardNotFound), http.StatusNotFound, "card not found"},
		{"invalid", &domain.ValidationError{Message: "nope"}, http.StatusUnprocessableEntity, "nope"},
		{"internal", errors.New("connection refused"), http.StatusInternalServerError, "internal server error"},
	}

	for _, failure := range failures {
		t.Run(failure.name, func(t *testing.T) {
			mux, review := newMux(t)
			review.EXPECT().Answer(mock.Anything, testUser, cardID, domain.GradeGood).
				Return(domain.State{}, failure.err).Once()

			rec := do(mux, http.MethodPost, "/api/review/cards/"+cardID.String(), `{"grade":"good"}`)

			require.Equal(t, failure.status, rec.Code)
			require.JSONEq(t, errorJSON(failure.message), rec.Body.String())
		})
	}
}

func TestRequestsWithoutUserAreUnauthorized(t *testing.T) {
	tests := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/review/queue"},
		{http.MethodPost, "/api/review/cards/" + uuid.New().String()},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			mux, _ := newMux(t)
			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, newRequest(tt.method, tt.path, `{"grade":"good"}`))

			require.Equal(t, http.StatusUnauthorized, rec.Code)
		})
	}
}
