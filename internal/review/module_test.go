package review_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-cards/internal/review"
	"github.com/aretedu/mneme-cards/internal/review/config"
	"github.com/aretedu/mneme-cards/internal/review/domain"
	"github.com/aretedu/mneme-cards/internal/review/usecase"
	"github.com/aretedu/mneme-cards/internal/review/usecase/mocks"
	"github.com/aretedu/mneme-kit/auth"
)

var (
	testTime   = time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	testUser   = uuid.New()
	testConfig = config.Config{MaxBodyBytes: 1024, DatabaseURL: "postgres://unused", NewCardsPerDay: 20}
)

func TestNewRejectsInvalidConfig(t *testing.T) {
	module, err := review.New(config.Config{}, nil, nil)

	require.ErrorContains(t, err, "database url is required")
	require.Nil(t, module)
}

func TestAnswerStoresScheduledState(t *testing.T) {
	repo := mocks.NewMockRepository(t)
	cards := mocks.NewMockCards(t)
	module, err := review.NewWith(testConfig, repo, cards, func() time.Time { return testTime })
	require.NoError(t, err)
	mux := http.NewServeMux()
	module.Routes(mux)
	card := usecase.Card{ID: uuid.New(), DeckID: uuid.New(), Title: "Q", Content: "A"}

	var saved domain.State
	cards.EXPECT().Get(mock.Anything, testUser, card.ID).Return(card, nil).Once()
	repo.EXPECT().Settings(mock.Anything, testUser, card.DeckID).Return(domain.Settings{}, false, nil).Once()
	repo.EXPECT().Find(mock.Anything, testUser, card.ID).Return(domain.State{}, false, nil).Once()
	repo.EXPECT().Record(mock.Anything, mock.Anything, mock.Anything).
		Run(func(_ context.Context, state domain.State, _ domain.LogEntry) { saved = state }).
		Return(nil).Once()

	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/review/cards/"+card.ID.String(), strings.NewReader(`{"grade":"good"}`))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(auth.WithUserID(req.Context(), testUser))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, card.ID, saved.CardID)
	require.Equal(t, testTime.AddDate(0, 0, 3), saved.DueAt)
	require.InDelta(t, domain.FSRSDefaultWeights[2], saved.Stability, 1e-9)
}

func TestForgetGoesThroughToRepository(t *testing.T) {
	repo := mocks.NewMockRepository(t)
	module, err := review.NewWith(testConfig, repo, mocks.NewMockCards(t), time.Now)
	require.NoError(t, err)
	ids := []uuid.UUID{uuid.New()}
	repo.EXPECT().DeleteByCards(mock.Anything, testUser, ids).Return(nil).Once()

	require.NoError(t, module.Forget(context.Background(), testUser, ids))
}
