package rest_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-cards/internal/cards/domain"
	"github.com/aretedu/mneme-kit/auth"
)

func imageRequest(method, path, contentType string, body io.Reader) *http.Request {
	req := httptest.NewRequestWithContext(context.Background(), method, path, body)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	return req.WithContext(auth.WithUserID(req.Context(), testUser))
}

func TestPutImage(t *testing.T) {
	mux, cards := newMux(t)
	card := newCard(t)
	image := domain.NewImage(uuid.New(), card.ID, testUser, uuid.NewV7(), "image/jpeg", 40, 30, 100, testTime)
	withImage := card
	withImage.Image = &image
	cards.EXPECT().SetImage(mock.Anything, testUser, card.ID, mock.Anything).
		Run(func(_ context.Context, _, _ uuid.UUID, r io.Reader) {
			body, _ := io.ReadAll(r)
			require.Equal(t, "raw-image", string(body))
		}).Return(withImage, nil).Once()
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, imageRequest(http.MethodPut, "/api/cards/"+card.ID.String()+"/image", "image/webp", strings.NewReader("raw-image")))

	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), fmt.Sprintf(`"image":{"id":%q,"url":"/api/cards/%s/image?v=%s","width":40,"height":30}`, image.ID, card.ID, image.ID))
}

func TestPutImageRejections(t *testing.T) {
	id := uuid.New().String()
	tests := []struct {
		name        string
		contentType string
		body        []byte
		status      int
		message     string
	}{
		{"svg", "image/svg+xml", []byte("<svg/>"), http.StatusUnsupportedMediaType, "content type must be image/jpeg, image/png or image/webp"},
		{"html", "text/html", []byte("<html>"), http.StatusUnsupportedMediaType, "content type must be image/jpeg, image/png or image/webp"},
		{"missing", "", []byte("x"), http.StatusUnsupportedMediaType, "content type must be image/jpeg, image/png or image/webp"},
		{"too large", "image/png", bytes.Repeat([]byte("x"), maxImageBytes+10), http.StatusRequestEntityTooLarge, "image is too large"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mux, _ := newMux(t)
			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, imageRequest(http.MethodPut, "/api/cards/"+id+"/image", tt.contentType, bytes.NewReader(tt.body)))

			require.Equal(t, tt.status, rec.Code)
			require.JSONEq(t, errorJSON(tt.message), rec.Body.String())
		})
	}
}

func TestPutImageDomainErrors(t *testing.T) {
	tests := []struct {
		err     error
		status  int
		message string
	}{
		{&domain.ImageError{Message: "image is damaged or not an image"}, http.StatusUnprocessableEntity, "image is damaged or not an image"},
		{domain.ErrNotFound, http.StatusNotFound, "card not found"},
	}
	for _, tt := range tests {
		mux, cards := newMux(t)
		id := uuid.New()
		cards.EXPECT().SetImage(mock.Anything, testUser, id, mock.Anything).Return(domain.Card{}, tt.err).Once()
		rec := httptest.NewRecorder()

		mux.ServeHTTP(rec, imageRequest(http.MethodPut, "/api/cards/"+id.String()+"/image", "image/png", strings.NewReader("x")))

		require.Equal(t, tt.status, rec.Code)
		require.JSONEq(t, errorJSON(tt.message), rec.Body.String())
	}
}

func TestGetImageServesSafely(t *testing.T) {
	mux, cards := newMux(t)
	id := uuid.New()
	image := domain.NewImage(uuid.New(), id, testUser, uuid.NewV7(), "image/png", 4, 3, 5, testTime)
	cards.EXPECT().OpenImage(mock.Anything, testUser, id).Return(io.NopCloser(strings.NewReader("12345-and-more")), image, nil).Once()
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, imageRequest(http.MethodGet, "/api/cards/"+id.String()+"/image", "", nil))

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "image/png", rec.Header().Get("Content-Type"))
	require.Equal(t, "5", rec.Header().Get("Content-Length"))
	require.Equal(t, "private, max-age=31536000, immutable", rec.Header().Get("Cache-Control"))
	require.Equal(t, "default-src 'none'; sandbox", rec.Header().Get("Content-Security-Policy"))
	require.Equal(t, "12345", rec.Body.String())
}

func TestGetImageMissing(t *testing.T) {
	mux, cards := newMux(t)
	id := uuid.New()
	cards.EXPECT().OpenImage(mock.Anything, testUser, id).Return(nil, domain.Image{}, domain.ErrImageNotFound).Once()
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, imageRequest(http.MethodGet, "/api/cards/"+id.String()+"/image", "", nil))

	require.Equal(t, http.StatusNotFound, rec.Code)
	require.JSONEq(t, errorJSON("image not found"), rec.Body.String())
}

func TestDeleteImage(t *testing.T) {
	mux, cards := newMux(t)
	id := uuid.New()
	cards.EXPECT().RemoveImage(mock.Anything, testUser, id).Return(nil).Once()
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, imageRequest(http.MethodDelete, "/api/cards/"+id.String()+"/image", "", nil))

	require.Equal(t, http.StatusNoContent, rec.Code)
}
