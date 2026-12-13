package rest_test

import (
	"net/http"
	"testing"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/cards/decks/domain"
)

func TestSetAILockEndpoint(t *testing.T) {
	mux, decks := newMux(t)
	deck := newDeck(t)
	deck.AILocked = true
	decks.EXPECT().SetAILock(mock.Anything, testUser, deck.ID, true).Return(deck, nil).Once()

	rec := do(mux, http.MethodPut, "/api/decks/"+deck.ID.String()+"/ai-lock", `{"locked":true}`)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), `"aiLocked":true`)
}

func TestSetAILockRequiresValue(t *testing.T) {
	mux, _ := newMux(t)

	rec := do(mux, http.MethodPut, "/api/decks/"+uuid.New().String()+"/ai-lock", `{}`)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.JSONEq(t, errorJSON("locked is required"), rec.Body.String())
}

func TestSetAILockOfForeignDeck(t *testing.T) {
	mux, decks := newMux(t)
	id := uuid.New()
	decks.EXPECT().SetAILock(mock.Anything, testUser, id, false).Return(domain.Deck{}, domain.ErrNotFound).Once()

	rec := do(mux, http.MethodPut, "/api/decks/"+id.String()+"/ai-lock", `{"locked":false}`)

	require.Equal(t, http.StatusNotFound, rec.Code)
}
