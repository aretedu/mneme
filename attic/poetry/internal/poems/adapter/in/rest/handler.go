package rest

import (
	"context"
	"errors"
	"net/http"
	"uuid"

	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/httpx"
	"github.com/aretedu/mneme-poetry/internal/poems/domain"
)

type Poems interface {
	List(ctx context.Context, userID uuid.UUID) ([]domain.Poem, error)
	Get(ctx context.Context, userID, id uuid.UUID) (domain.Poem, error)
	Create(
		ctx context.Context, userID uuid.UUID, folderID *uuid.UUID, in domain.Input, autoStress bool,
	) (domain.Poem, error)
	Update(
		ctx context.Context, userID, id uuid.UUID, in domain.Input, version *int, autoStress bool,
	) (domain.Poem, error)
	Move(ctx context.Context, userID, id uuid.UUID, folderID *uuid.UUID) (domain.Poem, error)
	Delete(ctx context.Context, userID, id uuid.UUID) error
	ListFolders(ctx context.Context, userID uuid.UUID) ([]domain.Folder, error)
	CreateFolder(ctx context.Context, userID uuid.UUID, name string, parentID *uuid.UUID) (domain.Folder, error)
	UpdateFolder(ctx context.Context, userID, id uuid.UUID, name string, parentID *uuid.UUID) (domain.Folder, error)
	DeleteFolder(ctx context.Context, userID, id uuid.UUID) error
}

type Handler struct {
	poems        Poems
	maxBodyBytes int64
}

func NewHandler(poems Poems, maxBodyBytes int64) *Handler {
	return &Handler{poems: poems, maxBodyBytes: maxBodyBytes}
}

func (h *Handler) Routes(mux *http.ServeMux) {
	mux.Handle("GET /api/poetry/poems", handle(h.list))
	mux.Handle("POST /api/poetry/poems", handle(h.create))
	mux.Handle("GET /api/poetry/poems/{id}", handle(h.get))
	mux.Handle("PUT /api/poetry/poems/{id}", handle(h.update))
	mux.Handle("DELETE /api/poetry/poems/{id}", handle(h.remove))
	mux.Handle("PUT /api/poetry/poems/{id}/folder", handle(h.move))
	mux.Handle("GET /api/poetry/folders", handle(h.listFolders))
	mux.Handle("POST /api/poetry/folders", handle(h.createFolder))
	mux.Handle("PUT /api/poetry/folders/{id}", handle(h.updateFolder))
	mux.Handle("DELETE /api/poetry/folders/{id}", handle(h.deleteFolder))
}

func handle(fn httpx.HandlerFunc) http.Handler {
	return httpx.Handle(fn, mapError)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	poems, err := h.poems.List(r.Context(), userID)
	if err != nil {
		return err
	}

	out := make([]summaryResponse, 0, len(poems))
	for _, p := range poems {
		out = append(out, toSummary(p))
	}

	return httpx.WriteJSON(w, http.StatusOK, map[string]any{"poems": out})
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	req, err := httpx.DecodeJSON[poemRequest](w, r, h.maxBodyBytes)
	if err != nil {
		return err
	}

	poem, err := h.poems.Create(r.Context(), userID, req.FolderID, req.input(), req.AutoStress)
	if err != nil {
		return err
	}

	w.Header().Set("Location", "/api/poetry/poems/"+poem.ID.String())

	return httpx.WriteJSON(w, http.StatusCreated, toPoem(poem))
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) error {
	userID, id, err := target(r, domain.ErrNotFound)
	if err != nil {
		return err
	}

	poem, err := h.poems.Get(r.Context(), userID, id)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toPoem(poem))
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) error {
	userID, id, err := target(r, domain.ErrNotFound)
	if err != nil {
		return err
	}

	req, err := httpx.DecodeJSON[poemRequest](w, r, h.maxBodyBytes)
	if err != nil {
		return err
	}

	poem, err := h.poems.Update(r.Context(), userID, id, req.input(), req.Version, req.AutoStress)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toPoem(poem))
}

func (h *Handler) remove(w http.ResponseWriter, r *http.Request) error {
	userID, id, err := target(r, domain.ErrNotFound)
	if err != nil {
		return err
	}

	if err := h.poems.Delete(r.Context(), userID, id); err != nil {
		return err
	}

	httpx.NoContent(w)

	return nil
}

func (h *Handler) move(w http.ResponseWriter, r *http.Request) error {
	userID, id, err := target(r, domain.ErrNotFound)
	if err != nil {
		return err
	}

	req, err := httpx.DecodeJSON[moveRequest](w, r, h.maxBodyBytes)
	if err != nil {
		return err
	}

	poem, err := h.poems.Move(r.Context(), userID, id, req.FolderID)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toSummary(poem))
}

func (h *Handler) listFolders(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	folders, err := h.poems.ListFolders(r.Context(), userID)
	if err != nil {
		return err
	}

	out := make([]folderResponse, 0, len(folders))
	for _, f := range folders {
		out = append(out, toFolder(f))
	}

	return httpx.WriteJSON(w, http.StatusOK, map[string]any{"folders": out})
}

func (h *Handler) createFolder(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	req, err := httpx.DecodeJSON[folderRequest](w, r, h.maxBodyBytes)
	if err != nil {
		return err
	}

	folder, err := h.poems.CreateFolder(r.Context(), userID, req.Name, req.ParentID)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusCreated, toFolder(folder))
}

func (h *Handler) updateFolder(w http.ResponseWriter, r *http.Request) error {
	userID, id, err := target(r, domain.ErrFolderNotFound)
	if err != nil {
		return err
	}

	req, err := httpx.DecodeJSON[folderRequest](w, r, h.maxBodyBytes)
	if err != nil {
		return err
	}

	folder, err := h.poems.UpdateFolder(r.Context(), userID, id, req.Name, req.ParentID)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toFolder(folder))
}

func (h *Handler) deleteFolder(w http.ResponseWriter, r *http.Request) error {
	userID, id, err := target(r, domain.ErrFolderNotFound)
	if err != nil {
		return err
	}

	if err := h.poems.DeleteFolder(r.Context(), userID, id); err != nil {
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
	case errors.Is(err, domain.ErrFolderNotFound):
		return httpx.NewError(http.StatusNotFound, domain.ErrFolderNotFound.Error())
	case errors.Is(err, domain.ErrFolderNotEmpty):
		return httpx.NewError(http.StatusConflict, domain.ErrFolderNotEmpty.Error())
	case errors.Is(err, domain.ErrNotFound):
		return httpx.NewError(http.StatusNotFound, domain.ErrNotFound.Error())
	case errors.Is(err, domain.ErrConflict):
		return httpx.NewError(http.StatusConflict, domain.ErrConflict.Error())
	}

	if validation, ok := errors.AsType[*domain.ValidationError](err); ok {
		return httpx.NewError(http.StatusUnprocessableEntity, validation.Message)
	}

	if errors.Is(err, domain.ErrInvalid) {
		return httpx.NewError(http.StatusUnprocessableEntity, domain.ErrInvalid.Error())
	}

	return nil
}
