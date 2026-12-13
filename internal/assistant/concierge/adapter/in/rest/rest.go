package rest

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"
	"uuid"

	"github.com/aretedu/mneme/internal/assistant/concierge/domain"
	"github.com/aretedu/mneme/internal/assistant/concierge/usecase"
	"github.com/aretedu/mneme/kit/auth"
	"github.com/aretedu/mneme/kit/httpx"
)

type Router interface {
	Handle(pattern string, handler http.Handler)
}

type Handler struct {
	service *usecase.Service
	maxBody int64
}

func NewHandler(service *usecase.Service, maxBody int64) *Handler {
	return &Handler{service: service, maxBody: maxBody}
}

func (h *Handler) Routes(mux Router) {
	mux.Handle("GET /api/assistant/chat/status", httpx.Handle(h.status, mapError))
	mux.Handle("GET /api/assistant/chat", httpx.Handle(h.history, mapError))
	mux.Handle("POST /api/assistant/chat", httpx.Handle(h.chat, mapError))
	mux.Handle("POST /api/assistant/chat/actions/{id}", httpx.Handle(h.confirm, mapError))
	mux.Handle("GET /api/assistant/reports", httpx.Handle(h.reports, mapError))
	mux.Handle("PATCH /api/assistant/reports/{id}", httpx.Handle(h.setStatus, mapError))
}

func (h *Handler) status(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	st, err := h.service.Status(r.Context(), userID)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, st)
}

type messageJSON struct {
	ID        uuid.UUID   `json:"id"`
	Role      domain.Role `json:"role"`
	Text      string      `json:"text"`
	CreatedAt time.Time   `json:"createdAt"`
}

func message(m domain.Message) messageJSON {
	return messageJSON{ID: m.ID, Role: m.Role, Text: m.Text, CreatedAt: m.CreatedAt}
}

type historyResponse struct {
	ConversationID *uuid.UUID    `json:"conversationId"`
	Messages       []messageJSON `json:"messages"`
}

func (h *Handler) history(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	hist, err := h.service.History(r.Context(), userID)
	if err != nil {
		return err
	}

	out := historyResponse{ConversationID: hist.ConversationID, Messages: make([]messageJSON, 0, len(hist.Messages))}
	for _, m := range hist.Messages {
		out.Messages = append(out.Messages, message(m))
	}

	return httpx.WriteJSON(w, http.StatusOK, out)
}

type chatRequest struct {
	ConversationID *uuid.UUID           `json:"conversationId"`
	New            bool                 `json:"new"`
	Text           string               `json:"text"`
	Page           domain.Page          `json:"page"`
	ClientErrors   []domain.ClientError `json:"clientErrors"`
	AppVersion     string               `json:"appVersion"`
	Ask            domain.AskMode       `json:"ask"`
}

type chatResponse struct {
	ConversationID uuid.UUID            `json:"conversationId"`
	Reply          messageJSON          `json:"reply"`
	Route          domain.Route         `json:"route,omitempty"`
	Clarify        domain.Clarify       `json:"clarify,omitempty"`
	Pending        *usecase.PendingView `json:"pending,omitempty"`
	Reported       bool                 `json:"reported"`
	Suggestions    []string             `json:"suggestions,omitempty"`
	Decks          []usecase.DeckLink   `json:"decks,omitempty"`
}

func response(out usecase.ChatOutput) chatResponse {
	return chatResponse{
		ConversationID: out.ConversationID, Reply: message(out.Reply), Route: out.Route,
		Clarify: out.Clarify, Pending: out.Pending, Reported: out.ReportID != nil, Suggestions: out.Suggestions,
		Decks: out.Decks,
	}
}

func (h *Handler) chat(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	body, err := httpx.DecodeJSON[chatRequest](w, r, h.maxBody)
	if err != nil {
		return err
	}

	in := usecase.ChatInput{
		ConversationID: body.ConversationID, New: body.New, Text: body.Text, Page: body.Page,
		ClientErrors: body.ClientErrors, AppVersion: body.AppVersion, UserAgent: r.UserAgent(),
		Timezone: r.Header.Get("X-Timezone"), Ask: body.Ask,
	}
	rc := http.NewResponseController(w)

	_ = rc.SetWriteDeadline(time.Now().Add(chatDeadline))
	if strings.Contains(r.Header.Get("Accept"), "text/event-stream") {
		return h.stream(w, r, rc, userID, in)
	}

	out, err := h.service.Chat(r.Context(), userID, in)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, response(out))
}

const (
	chatDeadline = 6 * time.Minute
	heartbeat    = 15 * time.Second
)

type streamError struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
}

func (h *Handler) stream(
	w http.ResponseWriter, r *http.Request, rc *http.ResponseController, userID uuid.UUID, in usecase.ChatInput,
) error {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	var mu sync.Mutex
	send := func(event string, v any) {
		raw, err := json.Marshal(v)
		if err != nil {
			return
		}

		mu.Lock()
		defer mu.Unlock()

		if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, raw); err == nil {
			_ = rc.Flush()
		}
	}

	done := make(chan struct{})
	defer close(done)

	go func() {
		t := time.NewTicker(heartbeat)
		defer t.Stop()

		for {
			select {
			case <-done:
				return
			case <-r.Context().Done():
				return
			case <-t.C:
				mu.Lock()
				if _, err := io.WriteString(w, ": ping\n\n"); err == nil {
					_ = rc.Flush()
				}

				mu.Unlock()
			}
		}
	}()
	ctx := usecase.WithProgress(r.Context(), func(s usecase.Step) { send("progress", s) })

	out, err := h.service.Chat(ctx, userID, in)
	if err != nil {
		if r.Context().Err() != nil {
			return nil
		}

		e := mapError(err)
		if e == nil {
			e = httpx.NewError(http.StatusInternalServerError, "internal error")
		}

		send("error", streamError{Status: e.Status, Message: e.Message})

		return nil
	}

	send("reply", response(out))

	return nil
}

type confirmRequest struct {
	Approve bool `json:"approve"`
}

func (h *Handler) confirm(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	id, ok := httpx.PathUUID(r, "id")
	if !ok {
		return domain.ErrNotFound
	}

	body, err := httpx.DecodeJSON[confirmRequest](w, r, 1024)
	if err != nil {
		return err
	}

	out, err := h.service.Confirm(r.Context(), userID, id, body.Approve)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, response(out))
}

type reportJSON struct {
	ID        uuid.UUID            `json:"id"`
	UserID    uuid.UUID            `json:"userId"`
	Kind      domain.ReportKind    `json:"kind"`
	Status    domain.ReportStatus  `json:"status"`
	Title     string               `json:"title"`
	Summary   string               `json:"summary"`
	Context   domain.ReportContext `json:"context"`
	CreatedAt time.Time            `json:"createdAt"`
	UpdatedAt time.Time            `json:"updatedAt"`
}

func (h *Handler) reports(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	list, err := h.service.Reports(r.Context(), userID, domain.ReportStatus(r.URL.Query().Get("status")))
	if err != nil {
		return err
	}

	out := make([]reportJSON, 0, len(list))
	for _, rep := range list {
		out = append(out, reportJSON{
			ID: rep.ID, UserID: rep.UserID, Kind: rep.Kind, Status: rep.Status,
			Title: rep.Title, Summary: rep.Summary, Context: rep.Context, CreatedAt: rep.CreatedAt,
			UpdatedAt: rep.UpdatedAt,
		})
	}

	return httpx.WriteJSON(w, http.StatusOK, map[string]any{"reports": out})
}

type statusRequest struct {
	Status domain.ReportStatus `json:"status"`
}

func (h *Handler) setStatus(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	id, ok := httpx.PathUUID(r, "id")
	if !ok {
		return domain.ErrNotFound
	}

	body, err := httpx.DecodeJSON[statusRequest](w, r, 1024)
	if err != nil {
		return err
	}

	if err := h.service.SetReportStatus(r.Context(), userID, id, body.Status); err != nil {
		return err
	}

	httpx.NoContent(w)

	return nil
}

func mapError(err error) *httpx.Error {
	if validation, ok := errors.AsType[*domain.ValidationError](err); ok {
		return httpx.NewError(http.StatusUnprocessableEntity, validation.Message)
	}

	switch {
	case errors.Is(err, domain.ErrNotFound):
		return httpx.NewError(http.StatusNotFound, "not found")
	case errors.Is(err, domain.ErrForbidden):
		return httpx.NewError(http.StatusNotFound, "not found")
	case errors.Is(err, domain.ErrDisabled):
		return httpx.NewError(http.StatusServiceUnavailable, domain.ErrDisabled.Error())
	case errors.Is(err, domain.ErrDailyLimit):
		return httpx.NewError(http.StatusTooManyRequests, "you have used today's AI budget; it renews at midnight UTC")
	case errors.Is(err, domain.ErrBusy):
		return httpx.NewError(http.StatusServiceUnavailable, "the assistant is busy right now; try again in a minute")
	}

	slog.Error("concierge failed", "err", err)

	return nil
}
