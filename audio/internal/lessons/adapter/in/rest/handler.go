package rest

import (
	"errors"
	"net/http"
	"time"
	"uuid"

	"github.com/aretedu/mneme-audio/internal/lessons/domain"
	"github.com/aretedu/mneme-audio/internal/lessons/usecase"
	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/httpx"
)

type Handler struct {
	jobs         usecase.Jobs
	maxBodyBytes int64
}

func NewHandler(jobs usecase.Jobs, maxBodyBytes int64) *Handler {
	return &Handler{jobs: jobs, maxBodyBytes: maxBodyBytes}
}

func (h *Handler) Routes(mux *http.ServeMux) {
	mux.Handle("GET /api/audio/jobs", handle(h.list))
	mux.Handle("GET /api/audio/jobs/{id}", handle(h.get))
	mux.Handle("DELETE /api/audio/jobs/{id}", handle(h.remove))
	mux.Handle("POST /api/audio/lessons", handle(h.createLesson))
	mux.Handle("POST /api/audio/lessons/{id}/rebuild", handle(h.rebuild))
}

func handle(fn httpx.HandlerFunc) http.Handler {
	return httpx.Handle(fn, mapError)
}

type lessonRequest struct {
	DeckID uuid.UUID     `json:"deckId"`
	Script domain.Script `json:"script"`
}

type jobResponse struct {
	ID         uuid.UUID           `json:"id"`
	Kind       domain.Kind         `json:"kind"`
	DeckID     uuid.UUID           `json:"deckId"`
	Title      string              `json:"title"`
	Status     domain.Status       `json:"status"`
	Progress   int                 `json:"progress"`
	FileID     *uuid.UUID          `json:"fileId"`
	URL        string              `json:"url,omitempty"`
	DurationMs int64               `json:"durationMs"`
	Error      string              `json:"error,omitempty"`
	Script     *domain.Script      `json:"script,omitempty"`
	Cards      []domain.LessonCard `json:"cards"`
	CreatedAt  time.Time           `json:"createdAt"`
	FinishedAt *time.Time          `json:"finishedAt"`
}

func toResponse(j domain.Job) jobResponse {
	out := jobResponse{
		ID: j.ID, Kind: j.Kind, DeckID: j.DeckID, Title: j.Title, Status: j.Status, Progress: j.Progress,
		FileID: j.FileID, DurationMs: j.DurationMs, Error: j.Error, Script: j.Script, Cards: j.Cards,
		CreatedAt: j.CreatedAt, FinishedAt: j.FinishedAt,
	}
	if out.Cards == nil {
		out.Cards = []domain.LessonCard{}
	}

	if j.FileID != nil {
		out.URL = "/api/drive/files/" + j.FileID.String() + "/content"
	}

	return out
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	jobs, err := h.jobs.List(r.Context(), userID)
	if err != nil {
		return err
	}

	out := make([]jobResponse, 0, len(jobs))
	for _, j := range jobs {
		out = append(out, toResponse(j))
	}

	return httpx.WriteJSON(w, http.StatusOK, map[string]any{"jobs": out})
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	id, ok := httpx.PathUUID(r, "id")
	if !ok {
		return domain.ErrNotFound
	}

	job, err := h.jobs.Get(r.Context(), userID, id)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toResponse(job))
}

func (h *Handler) remove(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	id, ok := httpx.PathUUID(r, "id")
	if !ok {
		return domain.ErrNotFound
	}

	if err := h.jobs.Remove(r.Context(), userID, id); err != nil {
		return err
	}

	httpx.NoContent(w)

	return nil
}

func (h *Handler) createLesson(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	req, err := httpx.DecodeJSON[lessonRequest](w, r, h.maxBodyBytes)
	if err != nil {
		return err
	}

	job, err := h.jobs.CreateLesson(r.Context(), userID, req.DeckID, req.Script)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusAccepted, toResponse(job))
}

type rebuildRequest struct {
	Exclude []uuid.UUID `json:"exclude"`
}

func (h *Handler) rebuild(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	id, ok := httpx.PathUUID(r, "id")
	if !ok {
		return domain.ErrNotFound
	}

	req, err := httpx.DecodeJSON[rebuildRequest](w, r, h.maxBodyBytes)
	if err != nil {
		return err
	}

	job, err := h.jobs.Rebuild(r.Context(), userID, id, req.Exclude)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusAccepted, toResponse(job))
}

func mapError(err error) *httpx.Error {
	switch {
	case errors.Is(err, domain.ErrNotEditable):
		return httpx.NewError(http.StatusConflict, domain.ErrNotEditable.Error())
	case errors.Is(err, domain.ErrNotFound):
		return httpx.NewError(http.StatusNotFound, domain.ErrNotFound.Error())
	case errors.Is(err, domain.ErrDeckNotFound):
		return httpx.NewError(http.StatusNotFound, domain.ErrDeckNotFound.Error())
	case errors.Is(err, domain.ErrTooManyJobs):
		return httpx.NewError(http.StatusTooManyRequests, domain.ErrTooManyJobs.Error())
	}

	if v, ok := errors.AsType[*domain.ValidationError](err); ok {
		return httpx.NewError(http.StatusUnprocessableEntity, v.Message)
	}

	return nil
}
