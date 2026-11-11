package rest_test

import (
	"net/http"
	"testing"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-cards/internal/decks/domain"
)

func TestSetVisibilityEndpoint(t *testing.T) {
	mux, decks := newMux(t)
	deck := newDeck(t)
	require.NoError(t, deck.SetVisibility(domain.Shared, "share-token-0123456789", testTime))
	deck.Origin = &domain.Origin{DeckID: uuid.New(), AuthorID: uuid.New()}
	decks.EXPECT().SetVisibility(mock.Anything, testUser, deck.ID, domain.Shared).Return(deck, nil).Once()

	rec := do(mux, http.MethodPut, "/api/decks/"+deck.ID.String()+"/visibility", `{"visibility":"shared"}`)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), `"visibility":"shared"`)
	require.Contains(t, rec.Body.String(), `"shareToken":"share-token-0123456789"`)
	require.Contains(t, rec.Body.String(), `"origin":{"deckId":"`+deck.Origin.DeckID.String())
}

func TestSetVisibilityRejectsUnknownValue(t *testing.T) {
	mux, _ := newMux(t)

	rec := do(mux, http.MethodPut, "/api/decks/"+uuid.New().String()+"/visibility", `{"visibility":"everyone"}`)

	require.Equal(t, http.StatusUnprocessableEntity, rec.Code)
	require.JSONEq(t, errorJSON("visibility must be one of private, shared, public"), rec.Body.String())
}

func TestRotateShareLinkEndpoint(t *testing.T) {
	mux, decks := newMux(t)
	id := uuid.New()
	decks.EXPECT().RotateShareLink(mock.Anything, testUser, id).Return(domain.Deck{}, &domain.ValidationError{Message: "only shared decks have a share link"}).Once()

	rec := do(mux, http.MethodPost, "/api/decks/"+id.String()+"/share-link", "")

	require.Equal(t, http.StatusUnprocessableEntity, rec.Code)
}
