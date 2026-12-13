package rest

import (
	"context"
	"errors"
	"net/http"
	"time"
	"uuid"

	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/httpx"
	"github.com/aretedu/mneme-poetry/internal/learning/domain"
	"github.com/aretedu/mneme-poetry/internal/learning/usecase"
)

type Learning interface {
	Lesson(ctx context.Context, userID, poemID uuid.UUID) (usecase.Lesson, error)
	Answer(ctx context.Context, userID, poemID uuid.UUID, key, mode string, grade domain.Grade) (usecase.Lesson, error)
	Reset(ctx context.Context, userID, poemID uuid.UUID) error
	Overview(ctx context.Context, userID uuid.UUID) ([]usecase.PoemOverview, error)
}

type Handler struct {
	learning     Learning
	maxBodyBytes int64
}

func NewHandler(learning Learning, maxBodyBytes int64) *Handler {
	return &Handler{learning: learning, maxBodyBytes: maxBodyBytes}
}

func (h *Handler) Routes(mux *http.ServeMux) {
	mux.Handle("GET /api/poetry/learning", handle(h.overview))
	mux.Handle("GET /api/poetry/poems/{id}/learning", handle(h.lesson))
	mux.Handle("POST /api/poetry/poems/{id}/learning/answers", handle(h.answer))
	mux.Handle("DELETE /api/poetry/poems/{id}/learning", handle(h.reset))
}

func handle(fn httpx.HandlerFunc) http.Handler {
	return httpx.Handle(fn, mapError)
}

type stanzaResponse struct {
	Index       int        `json:"index"`
	Key         string     `json:"key"`
	Stage       string     `json:"stage"`
	Started     bool       `json:"started"`
	HasImages   bool       `json:"hasImages"`
	DueAt       *time.Time `json:"dueAt"`
	Repetitions int        `json:"repetitions"`
	Lapses      int        `json:"lapses"`
	Interval    int        `json:"intervalDays"`
}

type stepResponse struct {
	Stanza    int    `json:"stanza"`
	StanzaKey string `json:"stanzaKey"`
	Mode      string `json:"mode"`
	Stanzas   []int  `json:"stanzas"`
}

type lessonResponse struct {
	Stanzas   []stanzaResponse `json:"stanzas"`
	Next      *stepResponse    `json:"next"`
	NextDueAt *time.Time       `json:"nextDueAt"`
}

func toLesson(l usecase.Lesson) lessonResponse {
	out := lessonResponse{Stanzas: make([]stanzaResponse, 0, len(l.Stanzas)), NextDueAt: l.NextDueAt}
	for _, s := range l.Stanzas {
		out.Stanzas = append(out.Stanzas, stanzaResponse{
			Index:       s.Stanza.Index,
			Key:         s.Stanza.Key,
			Stage:       string(s.Progress.Stage),
			Started:     s.Started,
			HasImages:   s.Stanza.HasImages,
			DueAt:       s.Progress.DueAt,
			Repetitions: s.Progress.Repetitions,
			Lapses:      s.Progress.Lapses,
			Interval:    s.Progress.IntervalDays,
		})
	}

	if l.Next != nil {
		out.Next = &stepResponse{
			Stanza: l.Next.Stanza.Index, StanzaKey: l.Next.Stanza.Key, Mode: l.Next.Mode, Stanzas: l.Next.Stanzas,
		}
	}

	return out
}

func (h *Handler) lesson(w http.ResponseWriter, r *http.Request) error {
	userID, poemID, err := target(r)
	if err != nil {
		return err
	}

	lesson, err := h.learning.Lesson(r.Context(), userID, poemID)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toLesson(lesson))
}

type answerRequest struct {
	StanzaKey string `json:"stanzaKey"`
	Mode      string `json:"mode"`
	Grade     string `json:"grade"`
}

func (h *Handler) answer(w http.ResponseWriter, r *http.Request) error {
	userID, poemID, err := target(r)
	if err != nil {
		return err
	}

	req, err := httpx.DecodeJSON[answerRequest](w, r, h.maxBodyBytes)
	if err != nil {
		return err
	}

	grade, err := domain.ParseGrade(req.Grade)
	if err != nil {
		return err
	}

	if req.StanzaKey == "" || len(req.StanzaKey) > 64 {
		return &domain.ValidationError{Message: "stanza key is required"}
	}

	lesson, err := h.learning.Answer(r.Context(), userID, poemID, req.StanzaKey, req.Mode, grade)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toLesson(lesson))
}

func (h *Handler) reset(w http.ResponseWriter, r *http.Request) error {
	userID, poemID, err := target(r)
	if err != nil {
		return err
	}

	if err := h.learning.Reset(r.Context(), userID, poemID); err != nil {
		return err
	}

	httpx.NoContent(w)

	return nil
}

type overviewResponse struct {
	PoemID    uuid.UUID  `json:"poemId"`
	Started   int        `json:"started"`
	Learned   int        `json:"learned"`
	Due       int        `json:"due"`
	NextDueAt *time.Time `json:"nextDueAt"`
}

func (h *Handler) overview(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	items, err := h.learning.Overview(r.Context(), userID)
	if err != nil {
		return err
	}

	out := make([]overviewResponse, 0, len(items))
	for _, o := range items {
		out = append(out, overviewResponse{
			PoemID: o.PoemID, Started: o.Started, Learned: o.Learned, Due: o.Due, NextDueAt: o.NextDueAt,
		})
	}

	return httpx.WriteJSON(w, http.StatusOK, map[string]any{"poems": out})
}

func target(r *http.Request) (uuid.UUID, uuid.UUID, error) {
	userID, err := auth.RequireUserID(r.Context())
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
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return httpx.NewError(http.StatusNotFound, domain.ErrNotFound.Error())
	case errors.Is(err, domain.ErrStale):
		return httpx.NewError(http.StatusConflict, domain.ErrStale.Error())
	}

	if validation, ok := errors.AsType[*domain.ValidationError](err); ok {
		return httpx.NewError(http.StatusUnprocessableEntity, validation.Message)
	}

	return nil
}
