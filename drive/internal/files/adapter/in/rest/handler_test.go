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

	"github.com/aretedu/mneme-drive/internal/files/adapter/in/rest"
	"github.com/aretedu/mneme-drive/internal/files/domain"
	"github.com/aretedu/mneme-drive/internal/files/usecase"
	"github.com/aretedu/mneme-drive/internal/files/usecase/mocks"
	"github.com/aretedu/mneme-kit/auth"
)

func serve(t *testing.T, files *mocks.MockFiles, user uuid.UUID, method, target string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	rest.NewHandler(files).Routes(mux)
	req := httptest.NewRequestWithContext(context.Background(), method, target, http.NoBody)
	req = req.WithContext(auth.WithUserID(req.Context(), user))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	return rec
}

func TestContentIsSandboxed(t *testing.T) {
	files := mocks.NewMockFiles(t)
	user, id := uuid.NewV7(), uuid.NewV7()
	files.EXPECT().Open(mock.Anything, user, id).Return(domain.File{ID: id, Name: "кіт \"1\"", ContentType: "image/png", Size: 3}, io.NopCloser(strings.NewReader("png")), nil)

	rec := serve(t, files, user, http.MethodGet, "/api/drive/files/"+id.String()+"/content")

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "png", rec.Body.String())
	require.Equal(t, "image/png", rec.Header().Get("Content-Type"))
	require.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
	require.Contains(t, rec.Header().Get("Content-Security-Policy"), "sandbox")
	require.True(t, strings.HasPrefix(rec.Header().Get("Content-Disposition"), "inline;"))
}

func TestContentOfSomeoneElsesFileIsNotFound(t *testing.T) {
	files := mocks.NewMockFiles(t)
	user, id := uuid.NewV7(), uuid.NewV7()
	files.EXPECT().Open(mock.Anything, user, id).Return(domain.File{}, nil, domain.ErrNotFound)

	rec := serve(t, files, user, http.MethodGet, "/api/drive/files/"+id.String()+"/content")

	require.Equal(t, http.StatusNotFound, rec.Code)
}

func TestListParsesQuery(t *testing.T) {
	files := mocks.NewMockFiles(t)
	user := uuid.NewV7()
	files.EXPECT().List(mock.Anything, user, usecase.ListQuery{Sort: usecase.SortSize, Limit: 21, Offset: 40}).Return([]domain.File{{ID: uuid.NewV7(), Service: "cards", Name: "a", ContentType: "image/png", Size: 9, CreatedAt: time.Now()}}, nil)

	rec := serve(t, files, user, http.MethodGet, "/api/drive/files?sort=size&limit=21&offset=40")

	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), `"service":"cards"`)
	require.Equal(t, http.StatusBadRequest, serve(t, files, user, http.MethodGet, "/api/drive/files?sort=name").Code)
	require.Equal(t, http.StatusBadRequest, serve(t, files, user, http.MethodGet, "/api/drive/files?limit=-1").Code)
}

func TestRemoveReturnsUsage(t *testing.T) {
	files := mocks.NewMockFiles(t)
	user, id := uuid.NewV7(), uuid.NewV7()
	files.EXPECT().Remove(mock.Anything, user, id).Return(usecase.Deleted{Files: 1, FreedBytes: 40}, nil)
	files.EXPECT().Usage(mock.Anything, user).Return(domain.Usage{UsedBytes: 10, QuotaBytes: 100, Files: 2}, nil)

	rec := serve(t, files, user, http.MethodDelete, "/api/drive/files/"+id.String())

	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, `{"files":1,"freedBytes":40,"usage":{"usedBytes":10,"quotaBytes":100,"files":2}}`, rec.Body.String())
}

func TestRequiresUser(t *testing.T) {
	mux := http.NewServeMux()
	rest.NewHandler(mocks.NewMockFiles(t)).Routes(mux)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/drive/usage", http.NoBody))

	require.Equal(t, http.StatusUnauthorized, rec.Code)
}
