package rest

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"uuid"

	"github.com/aretedu/mneme/internal/cards/cards/config"
	"github.com/aretedu/mneme/internal/cards/cards/domain"
	"github.com/aretedu/mneme/internal/cards/cards/usecase"
	"github.com/aretedu/mneme/kit/auth"
	"github.com/aretedu/mneme/kit/httpx"
)

type Handler struct {
	cards         usecase.Cards
	maxBodyBytes  int64
	maxImageBytes int64
}

func NewHandler(cards usecase.Cards, cfg config.Config) *Handler {
	return &Handler{cards: cards, maxBodyBytes: cfg.MaxBodyBytes, maxImageBytes: cfg.MaxImageBytes}
}

func (h *Handler) Routes(mux *http.ServeMux) {
	mux.Handle("GET /api/cards", handle(h.list))
	mux.Handle("POST /api/cards", handle(h.create))
	mux.Handle("GET /api/cards/{id}", handle(h.get))
	mux.Handle("PUT /api/cards/{id}", handle(h.update))
	mux.Handle("DELETE /api/cards/{id}", handle(h.remove))
	mux.Handle("PUT /api/cards/{id}/image", handle(h.putImage))
	mux.Handle("DELETE /api/cards/{id}/image", handle(h.removeImage))
	mux.Handle("GET /api/cards/{id}/image", handle(h.getImage))
}

func handle(fn httpx.HandlerFunc) http.Handler {
	return httpx.Handle(fn, mapError)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	filter, err := listFilter(r)
	if err != nil {
		return err
	}

	cards, err := h.cards.List(r.Context(), userID, filter)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toListResponse(cards))
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	req, err := httpx.DecodeJSON[cardRequest](w, r, h.maxBodyBytes)
	if err != nil {
		return err
	}

	card, err := h.cards.Create(r.Context(), userID, req.input())
	if err != nil {
		return err
	}

	w.Header().Set("Location", "/api/cards/"+card.ID.String())

	return httpx.WriteJSON(w, http.StatusCreated, toCardResponse(card))
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) error {
	userID, id, err := target(r)
	if err != nil {
		return err
	}

	card, err := h.cards.Get(r.Context(), userID, id)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toCardResponse(card))
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) error {
	userID, id, err := target(r)
	if err != nil {
		return err
	}

	req, err := httpx.DecodeJSON[cardRequest](w, r, h.maxBodyBytes)
	if err != nil {
		return err
	}

	card, err := h.cards.Update(r.Context(), userID, id, req.input())
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toCardResponse(card))
}

func (h *Handler) remove(w http.ResponseWriter, r *http.Request) error {
	userID, id, err := target(r)
	if err != nil {
		return err
	}

	if err := h.cards.Delete(r.Context(), userID, id); err != nil {
		return err
	}

	httpx.NoContent(w)

	return nil
}

var imageTypes = map[string]bool{"image/jpeg": true, "image/png": true, "image/webp": true}

func (h *Handler) putImage(w http.ResponseWriter, r *http.Request) error {
	userID, id, err := target(r)
	if err != nil {
		return err
	}

	mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if !imageTypes[mediaType] {
		return httpx.NewError(http.StatusUnsupportedMediaType,
			"content type must be image/jpeg, image/png or image/webp")
	}

	if r.ContentLength > h.maxImageBytes {
		return httpx.NewError(http.StatusRequestEntityTooLarge, "image is too large")
	}

	body := http.MaxBytesReader(w, r.Body, h.maxImageBytes+1)

	card, err := h.cards.SetImage(r.Context(), userID, id, body)
	if maxErr, ok := errors.AsType[*http.MaxBytesError](err); ok && maxErr != nil {
		return httpx.NewError(http.StatusRequestEntityTooLarge, "image is too large")
	}

	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toCardResponse(card))
}

func (h *Handler) removeImage(w http.ResponseWriter, r *http.Request) error {
	userID, id, err := target(r)
	if err != nil {
		return err
	}

	if err := h.cards.RemoveImage(r.Context(), userID, id); err != nil {
		return err
	}

	httpx.NoContent(w)

	return nil
}

func (h *Handler) getImage(w http.ResponseWriter, r *http.Request) error {
	userID, id, err := target(r)
	if err != nil {
		return err
	}

	body, image, err := h.cards.OpenImage(r.Context(), userID, id)
	if err != nil {
		return err
	}

	defer func() { _ = body.Close() }()
	ServeImage(w, body, image, "private")

	return nil
}

func ServeImage(w http.ResponseWriter, body io.Reader, image domain.Image, cacheScope string) {
	h := w.Header()
	h.Set("Content-Type", image.ContentType)
	h.Set("Content-Length", strconv.FormatInt(image.Size, 10))
	h.Set("Cache-Control", cacheScope+", max-age=31536000, immutable")
	h.Set("Content-Disposition", "inline")
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, io.LimitReader(body, image.Size))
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

func listFilter(r *http.Request) (usecase.ListFilter, error) {
	raw := r.URL.Query().Get("deckId")
	if raw == "" {
		return usecase.ListFilter{}, nil
	}

	deckID, err := uuid.Parse(raw)
	if err != nil || deckID == uuid.Nil() {
		return usecase.ListFilter{}, httpx.NewError(http.StatusBadRequest, "invalid deck id")
	}

	return usecase.ListFilter{DeckID: &deckID}, nil
}

func mapError(err error) *httpx.Error {
	if errors.Is(err, domain.ErrNotFound) {
		return httpx.NewError(http.StatusNotFound, domain.ErrNotFound.Error())
	}

	if errors.Is(err, domain.ErrImageNotFound) {
		return httpx.NewError(http.StatusNotFound, domain.ErrImageNotFound.Error())
	}

	if errors.Is(err, domain.ErrStorageFull) {
		return httpx.NewError(http.StatusInsufficientStorage, domain.ErrStorageFull.Error())
	}

	if rejected, ok := errors.AsType[*domain.ImageError](err); ok {
		return httpx.NewError(http.StatusUnprocessableEntity, rejected.Message)
	}

	if validation, ok := errors.AsType[*domain.ValidationError](err); ok {
		return httpx.NewError(http.StatusUnprocessableEntity, validation.Message)
	}

	if errors.Is(err, domain.ErrInvalid) {
		return httpx.NewError(http.StatusUnprocessableEntity, domain.ErrInvalid.Error())
	}

	return nil
}
