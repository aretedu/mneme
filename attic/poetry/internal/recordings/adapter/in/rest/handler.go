package rest

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"
	"uuid"

	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/httpx"
	"github.com/aretedu/mneme-poetry/internal/recordings/domain"
	"github.com/aretedu/mneme-poetry/internal/recordings/usecase"
)

type Recordings interface {
	List(ctx context.Context, userID, poemID uuid.UUID) ([]domain.Recording, error)
	Create(ctx context.Context, userID, poemID uuid.UUID, up usecase.Upload) (domain.Recording, error)
	Delete(ctx context.Context, userID, id uuid.UUID) error
}

type Handler struct {
	recordings Recordings
	maxBytes   int64
}

func NewHandler(recordings Recordings, maxBytes int64) *Handler {
	return &Handler{recordings: recordings, maxBytes: maxBytes}
}

func (h *Handler) Routes(mux *http.ServeMux) {
	mux.Handle("GET /api/poetry/poems/{id}/recordings", handle(h.list))
	mux.Handle("POST /api/poetry/poems/{id}/recordings", handle(h.create))
	mux.Handle("DELETE /api/poetry/recordings/{id}", handle(h.remove))
}

func handle(fn httpx.HandlerFunc) http.Handler {
	return httpx.Handle(fn, mapError)
}

type recordingResponse struct {
	ID          uuid.UUID `json:"id"`
	PoemID      uuid.UUID `json:"poemId"`
	StanzaKey   *string   `json:"stanzaKey"`
	FileID      uuid.UUID `json:"fileId"`
	URL         string    `json:"url"`
	ContentType string    `json:"contentType"`
	Size        int64     `json:"size"`
	DurationMs  int       `json:"durationMs"`
	CreatedAt   time.Time `json:"createdAt"`
}

func toResponse(r domain.Recording) recordingResponse {
	return recordingResponse{
		ID:          r.ID,
		PoemID:      r.PoemID,
		StanzaKey:   r.StanzaKey,
		FileID:      r.FileID,
		URL:         "/api/drive/files/" + r.FileID.String() + "/content",
		ContentType: r.ContentType,
		Size:        r.Size,
		DurationMs:  r.DurationMs,
		CreatedAt:   r.CreatedAt,
	}
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) error {
	userID, poemID, err := target(r, domain.ErrPoemNotFound)
	if err != nil {
		return err
	}

	list, err := h.recordings.List(r.Context(), userID, poemID)
	if err != nil {
		return err
	}

	out := make([]recordingResponse, 0, len(list))
	for _, rec := range list {
		out = append(out, toResponse(rec))
	}

	return httpx.WriteJSON(w, http.StatusOK, map[string]any{"recordings": out})
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) error {
	userID, poemID, err := target(r, domain.ErrPoemNotFound)
	if err != nil {
		return err
	}

	q := r.URL.Query()

	duration, err := strconv.Atoi(q.Get("durationMs"))
	if err != nil {
		return &domain.ValidationError{Message: "durationMs is required"}
	}

	var stanzaKey *string

	if key := q.Get("stanzaKey"); key != "" {
		if len(key) > 64 {
			return &domain.ValidationError{Message: "stanzaKey is not valid"}
		}

		stanzaKey = &key
	}

	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, h.maxBytes))
	if maxErr, ok := errors.AsType[*http.MaxBytesError](err); ok {
		return httpx.NewError(
			http.StatusRequestEntityTooLarge,
			"the recording is too large: at most "+strconv.FormatInt(maxErr.Limit>>20, 10)+" MiB",
		)
	}

	if err != nil {
		return err
	}

	if len(data) == 0 {
		return &domain.ValidationError{Message: "the recording is empty"}
	}

	rec, err := h.recordings.Create(r.Context(), userID, poemID, usecase.Upload{
		StanzaKey:   stanzaKey,
		ContentType: r.Header.Get("Content-Type"),
		DurationMs:  duration,
		Data:        data,
	})
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusCreated, toResponse(rec))
}

func (h *Handler) remove(w http.ResponseWriter, r *http.Request) error {
	userID, id, err := target(r, domain.ErrNotFound)
	if err != nil {
		return err
	}

	if err := h.recordings.Delete(r.Context(), userID, id); err != nil {
		return err
	}

	httpx.NoContent(w)

	return nil
}

func target(r *http.Request, missing error) (uuid.UUID, uuid.UUID, error) {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return uuid.UUID{}, uuid.UUID{}, err
	}

	id, ok := httpx.PathUUID(r, "id")
	if !ok {
		return uuid.UUID{}, uuid.UUID{}, missing
	}

	return userID, id, nil
}

func mapError(err error) *httpx.Error {
	switch {
	case errors.Is(err, domain.ErrPoemNotFound):
		return httpx.NewError(http.StatusNotFound, domain.ErrPoemNotFound.Error())
	case errors.Is(err, domain.ErrNotFound):
		return httpx.NewError(http.StatusNotFound, domain.ErrNotFound.Error())
	case errors.Is(err, domain.ErrStorageFull):
		return httpx.NewError(http.StatusInsufficientStorage, domain.ErrStorageFull.Error())
	}

	if validation, ok := errors.AsType[*domain.ValidationError](err); ok {
		return httpx.NewError(http.StatusUnprocessableEntity, validation.Message)
	}

	return nil
}
