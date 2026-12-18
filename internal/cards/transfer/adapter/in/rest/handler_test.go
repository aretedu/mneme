package rest_test

import (
	"bytes"
	"context"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/cards/transfer/adapter/in/rest"
	"github.com/aretedu/mneme/internal/cards/transfer/format"
	"github.com/aretedu/mneme/internal/cards/transfer/usecase"
	"github.com/aretedu/mneme/internal/cards/transfer/usecase/mocks"
	"github.com/aretedu/mneme/kit/auth"
)

var testUser = uuid.New()

func newMux(t *testing.T) (*http.ServeMux, *mocks.MockTransfer) {
	t.Helper()
	transfer := mocks.NewMockTransfer(t)
	limits := format.DefaultLimits()
	limits.MaxTextBytes = 64
	mux := http.NewServeMux()
	rest.NewHandler(transfer, limits).Routes(mux)

	return mux, transfer
}

func do(mux http.Handler, method, path string, body io.Reader) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(context.Background(), method, path, body)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	req = req.WithContext(auth.WithUserID(req.Context(), testUser))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	return rec
}

func TestImport(t *testing.T) {
	mux, transfer := newMux(t)
	deckID := uuid.New()
	target := uuid.New()
	folder := uuid.New()
	body := []byte(`{"format":"mneme-deck"}`)
	transfer.EXPECT().Import(mock.Anything, testUser, body, usecase.ImportOptions{DeckID: &target, FolderID: &folder, Name: "Words"}).
		Return(usecase.Imported{DeckID: deckID, Cards: 1}, nil).Once()

	rec := do(mux, http.MethodPost, "/api/decks/import?name=Words&deckId="+target.String()+"&folderId="+folder.String(), bytes.NewReader(body))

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
		{"bad deck id", "/api/decks/import?deckId=nope", []byte("x"), http.StatusBadRequest, "invalid deck id"},
		{"bad folder id", "/api/decks/import?folderId=00000000-0000-0000-0000-000000000000", []byte("x"), http.StatusBadRequest, "invalid folder id"},
		{"empty", "/api/decks/import", []byte{}, http.StatusBadRequest, "the file is empty"},
		{"too large", "/api/decks/import", bytes.Repeat([]byte("x"), 65), http.StatusRequestEntityTooLarge, "the document is too large"},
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

func TestImportRequiresJSON(t *testing.T) {
	mux, _ := newMux(t)
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/decks/import", strings.NewReader("question,answer"))
	req.Header.Set("Content-Type", "text/csv")
	req = req.WithContext(auth.WithUserID(req.Context(), testUser))
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	require.Equal(t, http.StatusUnsupportedMediaType, rec.Code)
}

func TestImportMapsDomainErrors(t *testing.T) {
	for _, tt := range []struct {
		err    error
		status int
	}{
		{&format.Error{Problems: []string{"card 1: answer is empty"}}, http.StatusUnprocessableEntity},
		{usecase.ErrNotFound, http.StatusNotFound},
		{usecase.ErrBusy, http.StatusTooManyRequests},
		{usecase.ErrStorageFull, http.StatusInsufficientStorage},
	} {
		mux, transfer := newMux(t)
		transfer.EXPECT().Import(mock.Anything, testUser, mock.Anything, mock.Anything).Return(usecase.Imported{}, tt.err).Once()

		rec := do(mux, http.MethodPost, "/api/decks/import", strings.NewReader("{}"))

		require.Equal(t, tt.status, rec.Code)
	}
}

func TestExportSetsSafeDownloadHeaders(t *testing.T) {
	mux, transfer := newMux(t)
	deckID := uuid.New()
	transfer.EXPECT().Export(mock.Anything, testUser, deckID).Return(usecase.Export{
		Filename:    "англійська.json",
		ContentType: "application/json",
		Write: func(w io.Writer) error {
			_, err := io.WriteString(w, "{}\n")
			return err
		},
	}, nil).Once()

	rec := do(mux, http.MethodGet, "/api/decks/"+deckID.String()+"/export", nil)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
	require.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
	disposition, params, err := mime.ParseMediaType(rec.Header().Get("Content-Disposition"))
	require.NoError(t, err)
	require.Equal(t, "attachment", disposition)
	require.Equal(t, "англійська.json", params["filename"])
	require.Equal(t, "{}\n", rec.Body.String())
}

func TestExportErrors(t *testing.T) {
	mux, transfer := newMux(t)
	id := uuid.New()
	transfer.EXPECT().Export(mock.Anything, testUser, id).Return(usecase.Export{}, usecase.ErrNotFound).Once()

	rec := do(mux, http.MethodGet, "/api/decks/"+id.String()+"/export", nil)
	require.Equal(t, http.StatusNotFound, rec.Code)
}

func TestSplit(t *testing.T) {
	mux, transfer := newMux(t)
	deck, second := uuid.New(), uuid.New()
	transfer.EXPECT().Split(mock.Anything, testUser, deck, 20).
		Return([]usecase.Deck{{ID: deck, Name: "A (1/2)"}, {ID: second, Name: "A (2/2)"}}, nil).Once()
	transfer.EXPECT().Split(mock.Anything, testUser, deck, 1).
		Return(nil, &usecase.SplitError{Message: "at most 50 parts; choose a larger part size"}).Once()

	rec := do(mux, http.MethodPost, "/api/decks/"+deck.String()+"/split", strings.NewReader(`{"size":20}`))
	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, `{"decks":[{"id":"`+deck.String()+`","name":"A (1/2)","folderId":null},`+
		`{"id":"`+second.String()+`","name":"A (2/2)","folderId":null}]}`, rec.Body.String())

	rec = do(mux, http.MethodPost, "/api/decks/"+deck.String()+"/split", strings.NewReader(`{"size":1}`))
	require.Equal(t, http.StatusUnprocessableEntity, rec.Code)
}
