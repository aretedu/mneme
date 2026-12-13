package rest

import (
	"context"
	"errors"
	"net/http"
	"time"
	"uuid"

	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/httpx"
	"github.com/aretedu/mneme-poetry/internal/associations/domain"
	"github.com/aretedu/mneme-poetry/internal/associations/usecase"
)

type Associations interface {
	List(ctx context.Context, userID, poemID uuid.UUID) ([]domain.Association, error)
	Create(
		ctx context.Context, userID, poemID uuid.UUID, start, end int, drawing domain.Drawing,
	) (domain.Association, error)
	Update(ctx context.Context, userID, id uuid.UUID, patch usecase.Patch) (domain.Association, error)
	Delete(ctx context.Context, userID, id uuid.UUID) error
}

type Handler struct {
	associations Associations
	maxBodyBytes int64
}

func NewHandler(associations Associations, maxBodyBytes int64) *Handler {
	return &Handler{associations: associations, maxBodyBytes: maxBodyBytes}
}

func (h *Handler) Routes(mux *http.ServeMux) {
	mux.Handle("GET /api/poetry/poems/{id}/associations", handle(h.list))
	mux.Handle("POST /api/poetry/poems/{id}/associations", handle(h.create))
	mux.Handle("PUT /api/poetry/associations/{id}", handle(h.update))
	mux.Handle("DELETE /api/poetry/associations/{id}", handle(h.remove))
}

func handle(fn httpx.HandlerFunc) http.Handler {
	return httpx.Handle(fn, mapError)
}

type associationRequest struct {
	LineStart *int            `json:"lineStart"`
	LineEnd   *int            `json:"lineEnd"`
	Drawing   *domain.Drawing `json:"drawing"`
}

type associationResponse struct {
	ID        uuid.UUID      `json:"id"`
	PoemID    uuid.UUID      `json:"poemId"`
	LineStart int            `json:"lineStart"`
	LineEnd   int            `json:"lineEnd"`
	Detached  bool           `json:"detached"`
	Drawing   domain.Drawing `json:"drawing"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
}

func toResponse(a domain.Association) associationResponse {
	return associationResponse{
		ID: a.ID, PoemID: a.PoemID, LineStart: a.LineStart, LineEnd: a.LineEnd,
		Detached: a.Detached, Drawing: a.Drawing, CreatedAt: a.CreatedAt, UpdatedAt: a.UpdatedAt,
	}
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) error {
	userID, poemID, err := target(r, domain.ErrPoemNotFound)
	if err != nil {
		return err
	}

	list, err := h.associations.List(r.Context(), userID, poemID)
	if err != nil {
		return err
	}

	out := make([]associationResponse, 0, len(list))
	for _, a := range list {
		out = append(out, toResponse(a))
	}

	return httpx.WriteJSON(w, http.StatusOK, map[string]any{"associations": out})
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) error {
	userID, poemID, err := target(r, domain.ErrPoemNotFound)
	if err != nil {
		return err
	}

	req, err := httpx.DecodeJSON[associationRequest](w, r, h.maxBodyBytes)
	if err != nil {
		return err
	}

	if req.LineStart == nil || req.Drawing == nil {
		return &domain.ValidationError{Message: "lineStart and drawing are required"}
	}

	end := *req.LineStart
	if req.LineEnd != nil {
		end = *req.LineEnd
	}

	a, err := h.associations.Create(r.Context(), userID, poemID, *req.LineStart, end, *req.Drawing)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusCreated, toResponse(a))
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) error {
	userID, id, err := target(r, domain.ErrNotFound)
	if err != nil {
		return err
	}

	req, err := httpx.DecodeJSON[associationRequest](w, r, h.maxBodyBytes)
	if err != nil {
		return err
	}

	patch := usecase.Patch{LineStart: req.LineStart, LineEnd: req.LineEnd, Drawing: req.Drawing}

	a, err := h.associations.Update(r.Context(), userID, id, patch)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toResponse(a))
}

func (h *Handler) remove(w http.ResponseWriter, r *http.Request) error {
	userID, id, err := target(r, domain.ErrNotFound)
	if err != nil {
		return err
	}

	if err := h.associations.Delete(r.Context(), userID, id); err != nil {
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
	}

	if validation, ok := errors.AsType[*domain.ValidationError](err); ok {
		return httpx.NewError(http.StatusUnprocessableEntity, validation.Message)
	}

	return nil
}
