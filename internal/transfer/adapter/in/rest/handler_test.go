package rest_test

import (
	"bytes"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-cards/internal/transfer/adapter/in/rest"
	"github.com/aretedu/mneme-cards/internal/transfer/format"
	"github.com/aretedu/mneme-cards/internal/transfer/usecase"
	"github.com/aretedu/mneme-cards/internal/transfer/usecase/mocks"
	"github.com/aretedu/mneme-kit/auth"
)

var testUser = uuid.New()

func newMux(t *testing.T) (*http.ServeMux, *mocks.MockTransfer) {
	t.Helper()
	transfer := mocks.NewMockTransfer(t)
	limits := format.DefaultLimits()
	limits.MaxTextBytes = 64
	limits.MaxArchiveBytes = 128
	mux := http.NewServeMux()
	rest.NewHandler(transfer, limits).Routes(mux)
	return mux, transfer
}

func do(mux http.Handler, method, path string, body io.Reader) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, body)
	req = req.WithContext(auth.WithUserID(req.Context(), testUser))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestImport(t *testing.T) {
	mux, transfer := newMux(t)
	deckID := uuid.New()
	target := uuid.New()
	transfer.EXPECT().Import(mock.Anything, testUser, usecase.CSV, []byte("a,b\n"), usecase.ImportOptions{DeckID: &target, Name: "Words"}).
		Return(usecase.Imported{DeckID: deckID, Cards: 1}, nil).Once()

	rec := do(mux, http.MethodPost, "/api/decks/import?format=csv&name=Words&deckId="+target.String(), strings.NewReader("a,b\n"))

	require.Equal(t, http.StatusCreated, rec.Code)
	require.JSONEq(t, `{"deckId":"`+deckID.String()+`","cards":1,"created":false}`, rec.Body.String())
}

func TestImportRejections(t *testing.T) {
	tests := []struct {
		name   string
		path   string
		body   []byte
		status int
		msg    string
	}{
		{"unknown format", "/api/decks/import?format=apkg", []byte("x"), http.StatusBadRequest, "format must be one of csv, tsv, json, yaml, zip"},
		{"bad deck id", "/api/decks/import?format=csv&deckId=nope", []byte("x"), http.StatusBadRequest, "invalid deck id"},
		{"empty", "/api/decks/import?format=csv", nil, http.StatusBadRequest, "the file is empty"},
		{"text too large", "/api/decks/import?format=json", bytes.Repeat([]byte("x"), 65), http.StatusRequestEntityTooLarge, "the file is too large"},
		{"archive too large", "/api/decks/import?format=zip", bytes.Repeat([]byte("x"), 129), http.StatusRequestEntityTooLarge, "the file is too large"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mux, _ := newMux(t)

			rec := do(mux, http.MethodPost, tt.path, bytes.NewReader(tt.body))

			require.Equal(t, tt.status, rec.Code)
			require.JSONEq(t, `{"error":"`+tt.msg+`"}`, rec.Body.String())
		})
	}
}

func TestImportMapsDomainErrors(t *testing.T) {
	for _, tt := range []struct {
		err    error
		status int
	}{
		{&format.Error{Problems: []string{"card 1: answer is empty"}}, http.StatusUnprocessableEntity},
		{usecase.ErrNotFound, http.StatusNotFound},
		{usecase.ErrBusy, http.StatusTooManyRequests},
	} {
		mux, transfer := newMux(t)
		transfer.EXPECT().Import(mock.Anything, testUser, usecase.CSV, mock.Anything, mock.Anything).Return(usecase.Imported{}, tt.err).Once()

		rec := do(mux, http.MethodPost, "/api/decks/import?format=csv", strings.NewReader("a,b"))

		require.Equal(t, tt.status, rec.Code)
	}
}

func TestExportSetsSafeDownloadHeaders(t *testing.T) {
	mux, transfer := newMux(t)
	deckID := uuid.New()
	transfer.EXPECT().Export(mock.Anything, testUser, deckID, usecase.YAML).Return(usecase.Export{
		Filename:    "англійська.yaml",
		ContentType: "application/yaml",
		Write: func(w io.Writer) error {
			_, err := io.WriteString(w, "format: mneme-deck\n")
			return err
		},
	}, nil).Once()

	rec := do(mux, http.MethodGet, "/api/decks/"+deckID.String()+"/export?format=yaml", nil)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "application/yaml", rec.Header().Get("Content-Type"))
	require.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
	disposition, params, err := mime.ParseMediaType(rec.Header().Get("Content-Disposition"))
	require.NoError(t, err)
	require.Equal(t, "attachment", disposition)
	require.Equal(t, "англійська.yaml", params["filename"])
	require.Equal(t, "format: mneme-deck\n", rec.Body.String())
}

func TestExportErrors(t *testing.T) {
	mux, transfer := newMux(t)
	id := uuid.New()
	transfer.EXPECT().Export(mock.Anything, testUser, id, usecase.CSV).Return(usecase.Export{}, usecase.ErrNotFound).Once()

	rec := do(mux, http.MethodGet, "/api/decks/"+id.String()+"/export?format=csv", nil)
	require.Equal(t, http.StatusNotFound, rec.Code)

	rec = do(mux, http.MethodGet, "/api/decks/"+id.String()+"/export?format=exe", nil)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}
