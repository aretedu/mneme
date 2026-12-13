package rest

import (
	"errors"
	"net/http"
	"uuid"

	"github.com/aretedu/mneme-cards/internal/decks/config"
	"github.com/aretedu/mneme-cards/internal/decks/domain"
	"github.com/aretedu/mneme-cards/internal/decks/usecase"
	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/httpx"
)

type Handler struct {
	decks        usecase.Decks
	maxBodyBytes int64
}

func NewHandler(decks usecase.Decks, cfg config.Config) *Handler {
	return &Handler{decks: decks, maxBodyBytes: cfg.MaxBodyBytes}
}

func (h *Handler) Routes(mux *http.ServeMux) {
	mux.Handle("GET /api/decks", handle(h.list))
	mux.Handle("POST /api/decks", handle(h.create))
	mux.Handle("GET /api/decks/{id}", handle(h.get))
	mux.Handle("PUT /api/decks/{id}", handle(h.update))
	mux.Handle("DELETE /api/decks/{id}", handle(h.remove))
	mux.Handle("PUT /api/decks/{id}/visibility", handle(h.setVisibility))
	mux.Handle("POST /api/decks/{id}/share-link", handle(h.rotateShareLink))
	mux.Handle("PUT /api/decks/{id}/folder", handle(h.moveDeck))
	mux.Handle("PUT /api/decks/{id}/ai-lock", handle(h.setAILock))
	mux.Handle("GET /api/folders", handle(h.listFolders))
	mux.Handle("POST /api/folders", handle(h.createFolder))
	mux.Handle("PUT /api/folders/{id}", handle(h.updateFolder))
	mux.Handle("DELETE /api/folders/{id}", handle(h.deleteFolder))
}

func handle(fn httpx.HandlerFunc) http.Handler {
	return httpx.Handle(fn, mapError)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	decks, err := h.decks.List(r.Context(), userID)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toListResponse(decks))
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	req, err := httpx.DecodeJSON[deckRequest](w, r, h.maxBodyBytes)
	if err != nil {
		return err
	}

	deck, err := h.decks.Create(r.Context(), userID, req.input())
	if err != nil {
		return err
	}

	w.Header().Set("Location", "/api/decks/"+deck.ID.String())

	return httpx.WriteJSON(w, http.StatusCreated, toDeckResponseWithOrigin(deck))
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) error {
	userID, id, err := target(r)
	if err != nil {
		return err
	}

	deck, err := h.decks.Get(r.Context(), userID, id)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toDeckResponseWithOrigin(deck))
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) error {
	userID, id, err := target(r)
	if err != nil {
		return err
	}

	req, err := httpx.DecodeJSON[deckRequest](w, r, h.maxBodyBytes)
	if err != nil {
		return err
	}

	deck, err := h.decks.Update(r.Context(), userID, id, req.input())
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toDeckResponseWithOrigin(deck))
}

func (h *Handler) remove(w http.ResponseWriter, r *http.Request) error {
	userID, id, err := target(r)
	if err != nil {
		return err
	}

	if err := h.decks.Delete(r.Context(), userID, id); err != nil {
		return err
	}

	httpx.NoContent(w)

	return nil
}

func (h *Handler) setVisibility(w http.ResponseWriter, r *http.Request) error {
	userID, id, err := target(r)
	if err != nil {
		return err
	}

	req, err := httpx.DecodeJSON[visibilityRequest](w, r, h.maxBodyBytes)
	if err != nil {
		return err
	}

	v, err := domain.ParseVisibility(req.Visibility)
	if err != nil {
		return err
	}

	deck, err := h.decks.SetVisibility(r.Context(), userID, id, v)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toDeckResponseWithOrigin(deck))
}

func (h *Handler) rotateShareLink(w http.ResponseWriter, r *http.Request) error {
	userID, id, err := target(r)
	if err != nil {
		return err
	}

	deck, err := h.decks.RotateShareLink(r.Context(), userID, id)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toDeckResponseWithOrigin(deck))
}

func target(r *http.Request) (userID, id uuid.UUID, err error) {
	userID, err = auth.RequireUserID(r.Context())
	if err != nil {
		return uuid.UUID{}, uuid.UUID{}, err
	}

	id, ok := httpx.PathUUID(r, "id")
	if !ok {
		return uuid.UUID{}, uuid.UUID{}, domain.ErrNotFound
	}

	return userID, id, nil
}

func mapError(err error) *httpx.Error {
	if errors.Is(err, domain.ErrFolderNotFound) {
		return httpx.NewError(http.StatusNotFound, domain.ErrFolderNotFound.Error())
	}

	if errors.Is(err, domain.ErrFolderNotEmpty) {
		return httpx.NewError(http.StatusConflict, domain.ErrFolderNotEmpty.Error())
	}

	if errors.Is(err, domain.ErrNotFound) {
		return httpx.NewError(http.StatusNotFound, domain.ErrNotFound.Error())
	}

	if validation, ok := errors.AsType[*domain.ValidationError](err); ok {
		return httpx.NewError(http.StatusUnprocessableEntity, validation.Message)
	}

	if errors.Is(err, domain.ErrInvalid) {
		return httpx.NewError(http.StatusUnprocessableEntity, domain.ErrInvalid.Error())
	}

	return nil
}

func (h *Handler) moveDeck(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	id, ok := httpx.PathUUID(r, "id")
	if !ok {
		return domain.ErrNotFound
	}

	req, err := httpx.DecodeJSON[moveRequest](w, r, h.maxBodyBytes)
	if err != nil {
		return err
	}

	deck, err := h.decks.MoveDeck(r.Context(), userID, id, req.FolderID)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toDeckResponse(deck))
}

func (h *Handler) setAILock(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	id, ok := httpx.PathUUID(r, "id")
	if !ok {
		return domain.ErrNotFound
	}

	req, err := httpx.DecodeJSON[aiLockRequest](w, r, h.maxBodyBytes)
	if err != nil {
		return err
	}

	if req.Locked == nil {
		return httpx.NewError(http.StatusBadRequest, "locked is required")
	}

	deck, err := h.decks.SetAILock(r.Context(), userID, id, *req.Locked)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toDeckResponse(deck))
}

func (h *Handler) listFolders(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	folders, err := h.decks.ListFolders(r.Context(), userID)
	if err != nil {
		return err
	}

	out := make([]folderResponse, 0, len(folders))
	for _, f := range folders {
		out = append(out, toFolderResponse(f))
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

	folder, err := h.decks.CreateFolder(r.Context(), userID, req.Name, req.ParentID)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusCreated, toFolderResponse(folder))
}

func (h *Handler) updateFolder(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	id, ok := httpx.PathUUID(r, "id")
	if !ok {
		return domain.ErrFolderNotFound
	}

	req, err := httpx.DecodeJSON[folderRequest](w, r, h.maxBodyBytes)
	if err != nil {
		return err
	}

	folder, err := h.decks.UpdateFolder(r.Context(), userID, id, req.Name, req.ParentID)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toFolderResponse(folder))
}

func (h *Handler) deleteFolder(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	id, ok := httpx.PathUUID(r, "id")
	if !ok {
		return domain.ErrFolderNotFound
	}

	if err := h.decks.DeleteFolder(r.Context(), userID, id); err != nil {
		return err
	}

	httpx.NoContent(w)

	return nil
}
