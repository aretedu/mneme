package rest

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"
	"uuid"

	"github.com/aretedu/mneme/internal/cards/review/config"
	"github.com/aretedu/mneme/internal/cards/review/domain"
	"github.com/aretedu/mneme/internal/cards/review/usecase"
	"github.com/aretedu/mneme/kit/auth"
	"github.com/aretedu/mneme/kit/httpx"
)

const (
	DefaultQueueLimit = 20
	MaxQueueLimit     = 100
	DefaultStatsDays  = 30
	MaxStatsDays      = 365
	TimezoneHeader    = "X-Timezone"
	maxTimezoneLength = 64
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
	mux.Handle("GET /api/review/stats", handle(h.stats))
	mux.Handle("GET /api/review/states", handle(h.states))
	mux.Handle("POST /api/review/cards/{id}/restore", handle(h.restore))
	mux.Handle("GET /api/review/settings", handle(h.settings))
	mux.Handle("PUT /api/review/settings", handle(h.saveSettings))
	mux.Handle("GET /api/review/session", handle(h.sessionCall(h.review.Session)))
	mux.Handle("POST /api/review/session/round", handle(h.sessionCall(h.review.StartRound)))
	mux.Handle("POST /api/review/session/answer", handle(h.answerInSession))
	mux.Handle("POST /api/review/session/undo", handle(h.sessionCall(h.review.Undo)))
	mux.Handle("POST /api/review/session/restart", handle(h.sessionCall(h.review.Restart)))
	mux.Handle("POST /api/review/session/shuffle", handle(h.sessionCall(h.review.Shuffle)))
}

type sessionFunc func(ctx context.Context, userID, deckID uuid.UUID, loc *time.Location) (usecase.SessionView, error)

func (h *Handler) sessionCall(fn sessionFunc) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		userID, err := auth.RequireUserID(r.Context())
		if err != nil {
			return err
		}

		deckID, err := requiredDeck(r)
		if err != nil {
			return err
		}

		loc, err := timezone(r)
		if err != nil {
			return err
		}

		view, err := fn(r.Context(), userID, deckID, loc)
		if err != nil {
			return err
		}

		return httpx.WriteJSON(w, http.StatusOK, toSessionResponse(view))
	}
}

func (h *Handler) answerInSession(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	deckID, err := requiredDeck(r)
	if err != nil {
		return err
	}

	loc, err := timezone(r)
	if err != nil {
		return err
	}

	req, err := httpx.DecodeJSON[sessionAnswerRequest](w, r, h.maxBodyBytes)
	if err != nil {
		return err
	}

	grade, err := domain.ParseGrade(req.Grade)
	if err != nil {
		return err
	}

	view, err := h.review.AnswerInSession(r.Context(), usecase.SessionAnswer{
		UserID: userID, DeckID: deckID, CardID: req.CardID, Grade: grade, Location: loc,
	})
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toSessionResponse(view))
}

func (h *Handler) states(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	deckID, err := deckFilter(r)
	if err != nil {
		return err
	}

	states, err := h.review.States(r.Context(), userID, deckID)
	if err != nil {
		return err
	}

	out := make([]stateResponse, 0, len(states))
	for _, state := range states {
		out = append(out, toStateResponse(state))
	}

	return httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handler) restore(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	cardID, ok := httpx.PathUUID(r, "id")
	if !ok {
		return domain.ErrCardNotFound
	}

	state, err := h.review.Restore(r.Context(), userID, cardID)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toStateResponse(state))
}

func (h *Handler) settings(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	deckID, err := requiredDeck(r)
	if err != nil {
		return err
	}

	settings, err := h.review.Settings(r.Context(), userID, deckID)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toSettingsResponse(settings))
}

func (h *Handler) saveSettings(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	deckID, err := requiredDeck(r)
	if err != nil {
		return err
	}

	req, err := httpx.DecodeJSON[settingsRequest](w, r, h.maxBodyBytes)
	if err != nil {
		return err
	}

	algorithm, err := domain.ParseAlgorithm(req.Algorithm)
	if err != nil {
		return err
	}

	settings, err := h.review.SaveSettings(r.Context(), userID, deckID, domain.Settings{
		Algorithm:   algorithm,
		RetireAfter: req.RetireAfter,
		Retention:   req.Retention,
	})
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toSettingsResponse(settings))
}

func requiredDeck(r *http.Request) (uuid.UUID, error) {
	deckID, err := deckFilter(r)
	if err != nil {
		return uuid.Nil(), err
	}

	if deckID == nil {
		return uuid.Nil(), httpx.NewError(http.StatusBadRequest, "deck id is required")
	}

	return *deckID, nil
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

func (h *Handler) stats(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	query, err := statsQuery(r)
	if err != nil {
		return err
	}

	stats, err := h.review.Stats(r.Context(), userID, query)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toStatsResponse(stats))
}

func queueQuery(r *http.Request) (usecase.QueueQuery, error) {
	deckID, err := deckFilter(r)
	if err != nil {
		return usecase.QueueQuery{}, err
	}

	limit, err := intParam(r, "limit", DefaultQueueLimit, MaxQueueLimit)
	if err != nil {
		return usecase.QueueQuery{}, err
	}

	loc, err := timezone(r)
	if err != nil {
		return usecase.QueueQuery{}, err
	}

	return usecase.QueueQuery{DeckID: deckID, Limit: limit, Location: loc}, nil
}

func statsQuery(r *http.Request) (usecase.StatsQuery, error) {
	deckID, err := deckFilter(r)
	if err != nil {
		return usecase.StatsQuery{}, err
	}

	days, err := intParam(r, "days", DefaultStatsDays, MaxStatsDays)
	if err != nil {
		return usecase.StatsQuery{}, err
	}

	loc, err := timezone(r)
	if err != nil {
		return usecase.StatsQuery{}, err
	}

	return usecase.StatsQuery{DeckID: deckID, Days: days, Location: loc}, nil
}

func deckFilter(r *http.Request) (*uuid.UUID, error) {
	raw := r.URL.Query().Get("deckId")
	if raw == "" {
		return nil, nil
	}

	deckID, err := uuid.Parse(raw)
	if err != nil || deckID == uuid.Nil() {
		return nil, httpx.NewError(http.StatusBadRequest, "invalid deck id")
	}

	return &deckID, nil
}

func intParam(r *http.Request, name string, fallback, maxValue int) (int, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return fallback, nil
	}

	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > maxValue {
		return 0, httpx.NewError(http.StatusBadRequest, fmt.Sprintf("%s must be between 1 and %d", name, maxValue))
	}

	return n, nil
}

func timezone(r *http.Request) (*time.Location, error) {
	name := r.Header.Get(TimezoneHeader)
	if name == "" {
		return time.UTC, nil
	}

	if name == "Local" || len(name) > maxTimezoneLength {
		return nil, httpx.NewError(http.StatusBadRequest, "invalid timezone")
	}

	loc, err := time.LoadLocation(name)
	if err != nil {
		return nil, httpx.NewError(http.StatusBadRequest, "invalid timezone")
	}

	return loc, nil
}

func mapError(err error) *httpx.Error {
	if errors.Is(err, domain.ErrDeckNotFound) {
		return httpx.NewError(http.StatusNotFound, domain.ErrDeckNotFound.Error())
	}

	if errors.Is(err, domain.ErrCardNotFound) {
		return httpx.NewError(http.StatusNotFound, domain.ErrCardNotFound.Error())
	}

	if usecase.IsSessionConflict(err) {
		return httpx.NewError(http.StatusConflict, err.Error())
	}

	if validation, ok := errors.AsType[*domain.ValidationError](err); ok {
		return httpx.NewError(http.StatusUnprocessableEntity, validation.Message)
	}

	if errors.Is(err, domain.ErrInvalid) {
		return httpx.NewError(http.StatusUnprocessableEntity, domain.ErrInvalid.Error())
	}

	return nil
}
