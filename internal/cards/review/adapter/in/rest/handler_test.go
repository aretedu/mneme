package rest_test

import (
	"context"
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

	"github.com/aretedu/mneme/internal/cards/review/adapter/in/rest"
	"github.com/aretedu/mneme/internal/cards/review/config"
	"github.com/aretedu/mneme/internal/cards/review/domain"
	"github.com/aretedu/mneme/internal/cards/review/usecase"
	"github.com/aretedu/mneme/internal/cards/review/usecase/mocks"
	"github.com/aretedu/mneme/kit/auth"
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

	req := httptest.NewRequestWithContext(context.Background(), method, path, reader)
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
	review.EXPECT().Queue(mock.Anything, testUser, usecase.QueueQuery{DeckID: &testDeck, Limit: 5, Location: time.UTC}).
		Return(usecase.Queue{
			Items: []usecase.Item{
				{Card: due, State: dueState},
				{Card: fresh, State: domain.NewState(testUser, fresh.ID)},
			},
			Due:      1,
			New:      3,
			NewTotal: 7,
		}, nil).Once()

	rec := do(mux, http.MethodGet, "/api/review/queue?deckId="+testDeck.String()+"&limit=5", "")

	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, fmt.Sprintf(`{
		"due": 1,
		"new": 3,
		"newTotal": 7,
		"retired": 0,
		"cards": [
			{"id":%q,"deckId":%q,"title":"Q2","content":"A2","front":{"blocks":[]},"back":{"blocks":[]},"image":null,"state":{
				"cardId":%q,"new":false,"ease":2.5,"intervalDays":1,"repetitions":1,"lapses":0,
				"stability":0,"difficulty":0,"streak":1,"reviews":1,"retired":false,
				"dueAt":"2026-11-04T12:00:00Z","reviewedAt":"2026-11-03T12:00:00Z","retiredAt":null}},
			{"id":%q,"deckId":%q,"title":"Q1","content":"A1","front":{"blocks":[]},"back":{"blocks":[]},"image":null,"state":{
				"cardId":%q,"new":true,"ease":2.5,"intervalDays":0,"repetitions":0,"lapses":0,
				"stability":0,"difficulty":0,"streak":0,"reviews":0,"retired":false,
				"dueAt":null,"reviewedAt":null,"retiredAt":null}}
		]
	}`, due.ID, testDeck, due.ID, fresh.ID, testDeck, fresh.ID), rec.Body.String())
}

func TestQueueDefaults(t *testing.T) {
	mux, review := newMux(t)
	review.EXPECT().Queue(mock.Anything, testUser, usecase.QueueQuery{Limit: rest.DefaultQueueLimit, Location: time.UTC}).
		Return(usecase.Queue{}, nil).Once()

	rec := do(mux, http.MethodGet, "/api/review/queue", "")

	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, `{"due":0,"new":0,"newTotal":0,"retired":0,"cards":[]}`, rec.Body.String())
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

func TestQueueUsesTimezoneHeader(t *testing.T) {
	mux, review := newMux(t)
	review.EXPECT().Queue(mock.Anything, testUser, mock.MatchedBy(func(q usecase.QueueQuery) bool {
		return q.Location.String() == "Europe/Kyiv"
	})).Return(usecase.Queue{}, nil).Once()
	req := newRequest(http.MethodGet, "/api/review/queue", "")
	req.Header.Set(rest.TimezoneHeader, "Europe/Kyiv")
	req = req.WithContext(auth.WithUserID(req.Context(), testUser))
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
}

func TestInvalidTimezoneIsRejected(t *testing.T) {
	for _, tz := range []string{"Mars/Olympus", "Local", "../../etc/passwd", strings.Repeat("A", 65)} {
		for _, path := range []string{"/api/review/queue", "/api/review/stats"} {
			t.Run(path+" "+tz[:min(len(tz), 16)], func(t *testing.T) {
				mux, _ := newMux(t)
				req := newRequest(http.MethodGet, path, "")
				req.Header.Set(rest.TimezoneHeader, tz)
				req = req.WithContext(auth.WithUserID(req.Context(), testUser))
				rec := httptest.NewRecorder()

				mux.ServeHTTP(rec, req)

				require.Equal(t, http.StatusBadRequest, rec.Code)
				require.JSONEq(t, errorJSON("invalid timezone"), rec.Body.String())
			})
		}
	}
}

func TestStats(t *testing.T) {
	mux, review := newMux(t)
	kyiv, err := time.LoadLocation("Europe/Kyiv")
	require.NoError(t, err)
	days := []domain.DayStats{
		{Day: time.Date(2026, 11, 2, 0, 0, 0, 0, kyiv)},
		{Day: time.Date(2026, 11, 3, 0, 0, 0, 0, kyiv), Reviews: 5, Again: 1, NewCards: 2, MatureReviews: 3, MatureAgain: 1},
	}
	review.EXPECT().Stats(mock.Anything, testUser, mock.MatchedBy(func(q usecase.StatsQuery) bool {
		return q.Days == 2 && q.DeckID != nil && *q.DeckID == testDeck && q.Location.String() == "Europe/Kyiv"
	})).Return(usecase.Stats{Days: days, Today: days[1], Retention: 2.0 / 3, HasRetention: true}, nil).Once()
	req := newRequest(http.MethodGet, "/api/review/stats?days=2&deckId="+testDeck.String(), "")
	req.Header.Set(rest.TimezoneHeader, "Europe/Kyiv")
	req = req.WithContext(auth.WithUserID(req.Context(), testUser))
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, `{
		"today": {"date":"2026-11-03","reviews":5,"again":1,"newCards":2,"matureReviews":3,"matureAgain":1},
		"retention": 0.6666666666666666,
		"days": [
			{"date":"2026-11-02","reviews":0,"again":0,"newCards":0,"matureReviews":0,"matureAgain":0},
			{"date":"2026-11-03","reviews":5,"again":1,"newCards":2,"matureReviews":3,"matureAgain":1}
		]
	}`, rec.Body.String())
}

func TestStatsDefaultsAndNullRetention(t *testing.T) {
	mux, review := newMux(t)
	day := domain.DayStats{Day: time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC)}
	review.EXPECT().Stats(mock.Anything, testUser, usecase.StatsQuery{Days: rest.DefaultStatsDays, Location: time.UTC}).
		Return(usecase.Stats{Days: []domain.DayStats{day}, Today: day}, nil).Once()

	rec := do(mux, http.MethodGet, "/api/review/stats", "")

	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), `"retention":null`)
}

func TestStatsRejectsInvalidDays(t *testing.T) {
	for _, raw := range []string{"0", "366", "week"} {
		t.Run(raw, func(t *testing.T) {
			mux, _ := newMux(t)

			rec := do(mux, http.MethodGet, "/api/review/stats?days="+raw, "")

			require.Equal(t, http.StatusBadRequest, rec.Code)
			require.JSONEq(t, errorJSON("days must be between 1 and 365"), rec.Body.String())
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
		"stability":0,"difficulty":0,"streak":1,"reviews":1,"retired":false,
		"dueAt":"2026-11-07T12:00:00Z","reviewedAt":"2026-11-03T12:00:00Z","retiredAt":null
	}`, cardID), rec.Body.String())
}

func TestSettings(t *testing.T) {
	mux, review := newMux(t)
	review.EXPECT().Settings(mock.Anything, testUser, testDeck).Return(usecase.DeckSettings{
		Settings:  domain.Settings{Algorithm: domain.AlgorithmAuto, Retention: 0.9},
		Effective: domain.AlgorithmFSRS,
	}, nil).Once()

	rec := do(mux, http.MethodGet, "/api/review/settings?deckId="+testDeck.String(), "")

	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, `{"algorithm":"auto","effective":"fsrs","retireAfter":0,"retention":0.9,"custom":false,"algorithms":["auto","sm2","fsrs","leitner"]}`, rec.Body.String())
	require.Equal(t, http.StatusBadRequest, do(mux, http.MethodGet, "/api/review/settings", "").Code)
}

func TestSaveSettings(t *testing.T) {
	mux, review := newMux(t)
	want := domain.Settings{Algorithm: domain.AlgorithmLeitner, RetireAfter: 3, Retention: 0.85}
	review.EXPECT().SaveSettings(mock.Anything, testUser, testDeck, want).
		Return(usecase.DeckSettings{Settings: want, Effective: domain.AlgorithmLeitner, Custom: true}, nil).Once()

	rec := do(mux, http.MethodPut, "/api/review/settings?deckId="+testDeck.String(), `{"algorithm":"leitner","retireAfter":3,"retention":0.85}`)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), `"custom":true`)
	require.Equal(t, http.StatusUnprocessableEntity, do(mux, http.MethodPut, "/api/review/settings?deckId="+testDeck.String(), `{"algorithm":"anki"}`).Code)
}

func TestSaveSettingsUnknownDeck(t *testing.T) {
	mux, review := newMux(t)
	review.EXPECT().SaveSettings(mock.Anything, testUser, testDeck, mock.Anything).Return(usecase.DeckSettings{}, domain.ErrDeckNotFound).Once()

	rec := do(mux, http.MethodPut, "/api/review/settings?deckId="+testDeck.String(), `{"algorithm":"auto","retention":0.9}`)

	require.Equal(t, http.StatusNotFound, rec.Code)
}

func TestRestore(t *testing.T) {
	mux, review := newMux(t)
	cardID := uuid.New()
	review.EXPECT().Restore(mock.Anything, testUser, cardID).Return(domain.NewState(testUser, cardID), nil).Once()

	rec := do(mux, http.MethodPost, "/api/review/cards/"+cardID.String()+"/restore", "")

	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), `"retired":false`)
}

func TestStates(t *testing.T) {
	mux, review := newMux(t)
	state := domain.NewState(testUser, uuid.New())
	review.EXPECT().States(mock.Anything, testUser, &testDeck).Return([]domain.State{state}, nil).Once()

	rec := do(mux, http.MethodGet, "/api/review/states?deckId="+testDeck.String(), "")

	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), state.CardID.String())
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
		{http.MethodGet, "/api/review/stats"},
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

func TestSessionRoutes(t *testing.T) {
	mux, review := newMux(t)
	view := usecase.SessionView{Kind: domain.SessionRound, Items: []usecase.Item{}, Due: 3, Repeats: 1, Reviewed: 2, CanUndo: true}
	review.EXPECT().Session(mock.Anything, testUser, testDeck, time.UTC).Return(view, nil).Once()
	review.EXPECT().StartRound(mock.Anything, testUser, testDeck, time.UTC).Return(view, nil).Once()
	review.EXPECT().Undo(mock.Anything, testUser, testDeck, time.UTC).Return(usecase.SessionView{}, domain.ErrNothingToUndo).Once()
	review.EXPECT().Restart(mock.Anything, testUser, testDeck, time.UTC).Return(view, nil).Once()
	review.EXPECT().Shuffle(mock.Anything, testUser, testDeck, time.UTC).Return(view, nil).Once()

	rec := do(mux, http.MethodGet, "/api/review/session?deckId="+testDeck.String(), "")
	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, `{"kind":"round","due":3,"new":0,"repeats":1,"reviewed":2,"waiting":0,"canUndo":true,"cards":[]}`,
		rec.Body.String())

	require.Equal(t, http.StatusOK, do(mux, http.MethodPost, "/api/review/session/round?deckId="+testDeck.String(), "").Code)
	require.Equal(t, http.StatusConflict, do(mux, http.MethodPost, "/api/review/session/undo?deckId="+testDeck.String(), "").Code)
	require.Equal(t, http.StatusOK, do(mux, http.MethodPost, "/api/review/session/restart?deckId="+testDeck.String(), "").Code)
	require.Equal(t, http.StatusOK, do(mux, http.MethodPost, "/api/review/session/shuffle?deckId="+testDeck.String(), "").Code)
	require.Equal(t, http.StatusBadRequest, do(mux, http.MethodGet, "/api/review/session", "").Code)
}

func TestAnswerInSessionRoute(t *testing.T) {
	mux, review := newMux(t)
	card := uuid.NewV7()
	review.EXPECT().AnswerInSession(mock.Anything, usecase.SessionAnswer{
		UserID: testUser, DeckID: testDeck, CardID: card, Grade: domain.GradeHard, Location: time.UTC,
	}).Return(usecase.SessionView{Kind: domain.SessionDue, Items: []usecase.Item{}}, nil).Once()
	review.EXPECT().AnswerInSession(mock.Anything, mock.Anything).Return(usecase.SessionView{}, domain.ErrNotCurrent).Once()

	path := "/api/review/session/answer?deckId=" + testDeck.String()
	body := `{"cardId":"` + card.String() + `","grade":"hard"}`

	require.Equal(t, http.StatusOK, do(mux, http.MethodPost, path, body).Code)
	require.Equal(t, http.StatusConflict, do(mux, http.MethodPost, path, body).Code)
	require.Equal(t, http.StatusUnprocessableEntity, do(mux, http.MethodPost, path, `{"cardId":"`+card.String()+`","grade":"meh"}`).Code)
}
