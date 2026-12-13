package rest_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/cards/registry/adapter/in/rest"
	"github.com/aretedu/mneme/internal/cards/registry/usecase"
	"github.com/aretedu/mneme/internal/cards/registry/usecase/mocks"
	"github.com/aretedu/mneme/kit/auth"
)

var (
	testUser  = uuid.New()
	published = time.Date(2026, 11, 11, 12, 0, 0, 0, time.UTC)
)

func newMux(t *testing.T) (*http.ServeMux, *mocks.MockRegistry) {
	t.Helper()
	registry := mocks.NewMockRegistry(t)
	mux := http.NewServeMux()
	rest.NewHandler(registry).Routes(mux)

	return mux, registry
}

func do(mux http.Handler, method, path string, signedIn bool) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(context.Background(), method, path, http.NoBody)
	if signedIn {
		req = req.WithContext(auth.WithUserID(req.Context(), testUser))
	}

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	return rec
}

func TestBrowse(t *testing.T) {
	mux, registry := newMux(t)
	author := uuid.New()
	deck := usecase.Deck{ID: uuid.New(), OwnerID: author, Name: "Go", PublishedAt: &published, Copies: 2, Origin: &usecase.Origin{DeckID: uuid.New(), AuthorID: uuid.New()}}
	registry.EXPECT().Browse(mock.Anything, "go", 10, 20).Return([]usecase.Summary{{
		Deck: deck, Access: usecase.AccessPublic, Cards: 5,
		Author: &usecase.Author{ID: author, DisplayName: "Ada", AvatarURL: "https://x/a.png"},
	}}, nil).Once()

	rec := do(mux, http.MethodGet, "/api/registry/decks?q=go&limit=10&offset=20", true)

	require.Equal(t, http.StatusOK, rec.Code)
	body := rec.Body.String()
	require.Contains(t, body, `"name":"Go"`)
	require.Contains(t, body, `"access":"public"`)
	require.Contains(t, body, `"author":{"id":"`+author.String()+`","displayName":"Ada","avatarUrl":"https://x/a.png"}`)
	require.Contains(t, body, `"origin":{"deckId":"`+deck.Origin.DeckID.String()+`","author":null}`)
	require.Contains(t, body, `"cards":5`)
	require.Contains(t, body, `"copies":2`)
}

func TestBrowseBadParams(t *testing.T) {
	mux, registry := newMux(t)
	rec := do(mux, http.MethodGet, "/api/registry/decks?limit=ten", true)
	require.Equal(t, http.StatusBadRequest, rec.Code)

	registry.EXPECT().Browse(mock.Anything, "", 500, 0).Return(nil, &usecase.ValidationError{Message: "limit must be 1..50 and offset 0..10000"}).Once()
	rec = do(mux, http.MethodGet, "/api/registry/decks?limit=500", true)
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.JSONEq(t, `{"error":"limit must be 1..50 and offset 0..10000"}`, rec.Body.String())
}

func TestDetailBuildsImageURLs(t *testing.T) {
	deck := usecase.Deck{ID: uuid.New(), OwnerID: uuid.New(), Name: "Go"}
	card := usecase.Card{ID: uuid.New(), Title: "Q", Content: "A", Image: &usecase.Image{ID: uuid.New(), Width: 4, Height: 3}}
	detail := usecase.Detail{Summary: usecase.Summary{Deck: deck, Access: usecase.AccessShared, Cards: 1}, Cards: []usecase.Card{card}}

	t.Run("public", func(t *testing.T) {
		mux, registry := newMux(t)
		registry.EXPECT().Public(mock.Anything, deck.ID).Return(detail, nil).Once()

		rec := do(mux, http.MethodGet, "/api/registry/decks/"+deck.ID.String(), true)

		require.Equal(t, http.StatusOK, rec.Code)
		require.Contains(t, rec.Body.String(), `"url":"/api/registry/decks/`+deck.ID.String()+`/cards/`+card.ID.String()+`/image?v=`+card.Image.ID.String()+`"`)
		require.Contains(t, rec.Body.String(), `"truncated":false`)
	})

	t.Run("shared", func(t *testing.T) {
		mux, registry := newMux(t)
		registry.EXPECT().Shared(mock.Anything, "tok-0123456789abcdefghij").Return(detail, nil).Once()

		rec := do(mux, http.MethodGet, "/api/registry/shared/tok-0123456789abcdefghij", true)

		require.Equal(t, http.StatusOK, rec.Code)
		require.Contains(t, rec.Body.String(), `"url":"/api/registry/shared/tok-0123456789abcdefghij/cards/`+card.ID.String())
		require.Contains(t, rec.Body.String(), `"access":"shared"`)
	})
}

func TestCopy(t *testing.T) {
	mux, registry := newMux(t)
	id := uuid.New()
	copyID := uuid.New()
	registry.EXPECT().CopyPublic(mock.Anything, testUser, id).Return(usecase.Copied{DeckID: copyID, Cards: 3}, nil).Once()
	registry.EXPECT().CopyShared(mock.Anything, testUser, "tok").Return(usecase.Copied{}, usecase.ErrNotFound).Once()

	rec := do(mux, http.MethodPost, "/api/registry/decks/"+id.String()+"/copy", true)
	require.Equal(t, http.StatusCreated, rec.Code)
	require.JSONEq(t, `{"deckId":"`+copyID.String()+`","cards":3}`, rec.Body.String())

	rec = do(mux, http.MethodPost, "/api/registry/shared/tok/copy", true)
	require.Equal(t, http.StatusNotFound, rec.Code)
	require.JSONEq(t, `{"error":"deck not found"}`, rec.Body.String())
}

func TestImages(t *testing.T) {
	mux, registry := newMux(t)
	deckID, cardID := uuid.New(), uuid.New()
	registry.EXPECT().PublicImage(mock.Anything, deckID, cardID).Return(io.NopCloser(strings.NewReader("abcdef")), usecase.ImageInfo{ContentType: "image/jpeg", Size: 3}, nil).Once()
	registry.EXPECT().SharedImage(mock.Anything, "tok", cardID).Return(nil, usecase.ImageInfo{}, usecase.ErrImageNotFound).Once()

	rec := do(mux, http.MethodGet, "/api/registry/decks/"+deckID.String()+"/cards/"+cardID.String()+"/image", true)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "abc", rec.Body.String())
	require.Equal(t, "image/jpeg", rec.Header().Get("Content-Type"))
	require.Equal(t, "default-src 'none'; sandbox", rec.Header().Get("Content-Security-Policy"))

	rec = do(mux, http.MethodGet, "/api/registry/shared/tok/cards/"+cardID.String()+"/image", true)
	require.Equal(t, http.StatusNotFound, rec.Code)
}

func TestRequiresUser(t *testing.T) {
	id := uuid.New().String()
	for _, tt := range []struct{ method, path string }{
		{http.MethodGet, "/api/registry/decks"},
		{http.MethodGet, "/api/registry/decks/" + id},
		{http.MethodPost, "/api/registry/decks/" + id + "/copy"},
		{http.MethodGet, "/api/registry/shared/tok"},
		{http.MethodPost, "/api/registry/shared/tok/copy"},
	} {
		mux, _ := newMux(t)

		rec := do(mux, tt.method, tt.path, false)

		require.Equal(t, http.StatusUnauthorized, rec.Code, tt.path)
	}
}

func TestAuthors(t *testing.T) {
	mux, registry := newMux(t)
	a := uuid.New()
	registry.EXPECT().Authors(mock.Anything, []uuid.UUID{a}).Return([]usecase.Author{{ID: a, DisplayName: "Ada"}}, nil).Once()

	rec := do(mux, http.MethodGet, "/api/registry/authors?id="+a.String(), true)
	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, `{"authors":[{"id":"`+a.String()+`","displayName":"Ada","avatarUrl":""}]}`, rec.Body.String())

	rec = do(mux, http.MethodGet, "/api/registry/authors?id=nope", true)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}
