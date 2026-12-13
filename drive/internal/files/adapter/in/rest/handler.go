package rest

import (
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"time"
	"uuid"

	"github.com/aretedu/mneme-drive/internal/files/domain"
	"github.com/aretedu/mneme-drive/internal/files/usecase"
	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/httpx"
)

const defaultPageSize = 50

type Handler struct {
	files usecase.Files
}

func NewHandler(files usecase.Files) *Handler {
	return &Handler{files: files}
}

func (h *Handler) Routes(mux *http.ServeMux) {
	mux.Handle("GET /api/drive/usage", handle(h.usage))
	mux.Handle("GET /api/drive/files", handle(h.list))
	mux.Handle("GET /api/drive/files/{id}/content", handle(h.content))
	mux.Handle("DELETE /api/drive/files/{id}", handle(h.remove))
}

func handle(fn httpx.HandlerFunc) http.Handler {
	return httpx.Handle(fn, mapError)
}

type usageResponse struct {
	UsedBytes  int64 `json:"usedBytes"`
	QuotaBytes int64 `json:"quotaBytes"`
	Files      int64 `json:"files"`
}

type fileResponse struct {
	ID          uuid.UUID `json:"id"`
	Service     string    `json:"service"`
	Name        string    `json:"name"`
	ContentType string    `json:"contentType"`
	Size        int64     `json:"size"`
	CreatedAt   time.Time `json:"createdAt"`
}

type deletedResponse struct {
	Files      int64         `json:"files"`
	FreedBytes int64         `json:"freedBytes"`
	Usage      usageResponse `json:"usage"`
}

func (h *Handler) usage(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	usage, err := h.files.Usage(r.Context(), userID)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toUsage(usage))
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	q := r.URL.Query()

	query := usecase.ListQuery{Sort: usecase.SortRecent, Limit: defaultPageSize}
	switch q.Get("sort") {
	case "", string(usecase.SortRecent):
	case string(usecase.SortSize):
		query.Sort = usecase.SortSize
	default:
		return httpx.NewError(http.StatusBadRequest, "sort must be recent or size")
	}

	if query.Limit, err = intParam(q.Get("limit"), defaultPageSize); err != nil {
		return err
	}

	if query.Offset, err = intParam(q.Get("offset"), 0); err != nil {
		return err
	}

	files, err := h.files.List(r.Context(), userID, query)
	if err != nil {
		return err
	}

	out := make([]fileResponse, 0, len(files))
	for _, f := range files {
		out = append(out, fileResponse{
			ID: f.ID, Service: f.Service, Name: f.Name, ContentType: f.ContentType,
			Size: f.Size, CreatedAt: f.CreatedAt,
		})
	}

	return httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handler) content(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	fileID, ok := httpx.PathUUID(r, "id")
	if !ok {
		return domain.ErrNotFound
	}

	file, body, err := h.files.Open(r.Context(), userID, fileID)
	if err != nil {
		return err
	}
	defer body.Close()

	header := w.Header()
	header.Set("Content-Type", file.ContentType)
	header.Set("Content-Length", strconv.FormatInt(file.Size, 10))
	header.Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": file.Name}))
	header.Set("Cache-Control", "private, max-age=3600")
	header.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	header.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)

	if _, err := io.Copy(w, body); err != nil {
		slog.WarnContext(r.Context(), "file download interrupted", "file_id", fileID.String(), "err", err)
	}

	return nil
}

func (h *Handler) remove(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	fileID, ok := httpx.PathUUID(r, "id")
	if !ok {
		return domain.ErrNotFound
	}

	deleted, err := h.files.Remove(r.Context(), userID, fileID)
	if err != nil {
		return err
	}

	usage, err := h.files.Usage(r.Context(), userID)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, deletedResponse{
		Files: deleted.Files, FreedBytes: deleted.FreedBytes, Usage: toUsage(usage),
	})
}

func toUsage(u domain.Usage) usageResponse {
	return usageResponse{UsedBytes: u.UsedBytes, QuotaBytes: u.QuotaBytes, Files: u.Files}
}

func intParam(raw string, fallback int) (int, error) {
	if raw == "" {
		return fallback, nil
	}

	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 || n > 1_000_000 {
		return 0, httpx.NewError(http.StatusBadRequest, "invalid number "+strconv.Quote(raw))
	}

	return n, nil
}

func mapError(err error) *httpx.Error {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return httpx.NewError(http.StatusNotFound, domain.ErrNotFound.Error())
	case errors.Is(err, domain.ErrInvalid):
		return httpx.NewError(http.StatusBadRequest, err.Error())
	}

	return nil
}
