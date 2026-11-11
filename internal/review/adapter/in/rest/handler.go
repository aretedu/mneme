package rest

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"uuid"

	"github.com/dev/anki/internal/platform/auth"
	"github.com/dev/anki/internal/platform/httpx"
	"github.com/dev/anki/internal/review/config"
	"github.com/dev/anki/internal/review/domain"
	"github.com/dev/anki/internal/review/usecase"
)

const (
	DefaultQueueLimit = 20
	MaxQueueLimit     = 100
)

type Handler struct {
	review       usecase.Review
	maxBodyBytes int64
}

func NewHandler(review usecase.Review, cfg config.Config) *Handler {
	return &Handler{review: review, maxBodyBytes: cfg.MaxBodyBytes}
}

func (h *Handler) Routes(mux *http.ServeMux) {
	mux.Handle("GET /api/review/queue", handle(h.queue))
	mux.Handle("POST /api/review/cards/{id}", handle(h.answer))
}

func handle(fn httpx.HandlerFunc) http.Handler {
	return httpx.Handle(fn, mapError)
}

func (h *Handler) queue(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}
	query, err := queueQuery(r)
	if err != nil {
		return err
	}

	queue, err := h.review.Queue(r.Context(), userID, query)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(w, http.StatusOK, toQueueResponse(queue))
}

func (h *Handler) answer(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}
	cardID, ok := httpx.PathUUID(r, "id")
	if !ok {
		return domain.ErrCardNotFound
	}
	req, err := httpx.DecodeJSON[answerRequest](w, r, h.maxBodyBytes)
	if err != nil {
		return err
	}
	grade, err := domain.ParseGrade(req.Grade)
	if err != nil {
		return err
	}

	state, err := h.review.Answer(r.Context(), userID, cardID, grade)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(w, http.StatusOK, toStateResponse(state))
}

func queueQuery(r *http.Request) (usecase.QueueQuery, error) {
	values := r.URL.Query()
	query := usecase.QueueQuery{Limit: DefaultQueueLimit}

	if raw := values.Get("deckId"); raw != "" {
		deckID, err := uuid.Parse(raw)
		if err != nil || deckID == uuid.Nil() {
			return usecase.QueueQuery{}, httpx.NewError(http.StatusBadRequest, "invalid deck id")
		}
		query.DeckID = &deckID
	}

	if raw := values.Get("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil || limit < 1 || limit > MaxQueueLimit {
			return usecase.QueueQuery{}, httpx.NewError(http.StatusBadRequest, fmt.Sprintf("limit must be between 1 and %d", MaxQueueLimit))
		}
		query.Limit = limit
	}
	return query, nil
}

func mapError(err error) *httpx.Error {
	if errors.Is(err, domain.ErrCardNotFound) {
		return httpx.NewError(http.StatusNotFound, domain.ErrCardNotFound.Error())
	}
	if validation, ok := errors.AsType[*domain.ValidationError](err); ok {
		return httpx.NewError(http.StatusUnprocessableEntity, validation.Message)
	}
	if errors.Is(err, domain.ErrInvalid) {
		return httpx.NewError(http.StatusUnprocessableEntity, domain.ErrInvalid.Error())
	}
	return nil
}
