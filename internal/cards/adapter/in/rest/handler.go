package rest

import (
	"errors"
	"net/http"
	"uuid"

	"github.com/aretedu/mneme-cards/internal/cards/config"
	"github.com/aretedu/mneme-cards/internal/cards/domain"
	"github.com/aretedu/mneme-cards/internal/cards/usecase"
	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/httpx"
)

type Handler struct {
	cards        usecase.Cards
	maxBodyBytes int64
}

func NewHandler(cards usecase.Cards, cfg config.Config) *Handler {
	return &Handler{cards: cards, maxBodyBytes: cfg.MaxBodyBytes}
}

func (h *Handler) Routes(mux *http.ServeMux) {
	mux.Handle("GET /api/cards", handle(h.list))
	mux.Handle("POST /api/cards", handle(h.create))
	mux.Handle("GET /api/cards/{id}", handle(h.get))
	mux.Handle("PUT /api/cards/{id}", handle(h.update))
	mux.Handle("DELETE /api/cards/{id}", handle(h.remove))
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
	if validation, ok := errors.AsType[*domain.ValidationError](err); ok {
		return httpx.NewError(http.StatusUnprocessableEntity, validation.Message)
	}
	if errors.Is(err, domain.ErrInvalid) {
		return httpx.NewError(http.StatusUnprocessableEntity, domain.ErrInvalid.Error())
	}
	return nil
}
