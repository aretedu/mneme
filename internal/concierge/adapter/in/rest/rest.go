package rest

import (
	"errors"
	"log/slog"
	"net/http"
	"time"
	"uuid"

	"github.com/aretedu/mneme-assistant/internal/concierge/domain"
	"github.com/aretedu/mneme-assistant/internal/concierge/usecase"
	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/httpx"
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
}

type chatResponse struct {
	ConversationID uuid.UUID            `json:"conversationId"`
	Reply          messageJSON          `json:"reply"`
	Route          domain.Route         `json:"route,omitempty"`
	Clarify        domain.Clarify       `json:"clarify,omitempty"`
	Pending        *usecase.PendingView `json:"pending,omitempty"`
	Reported       bool                 `json:"reported"`
	Suggestions    []string             `json:"suggestions,omitempty"`
}

func response(out usecase.ChatOutput) chatResponse {
	return chatResponse{ConversationID: out.ConversationID, Reply: message(out.Reply), Route: out.Route, Clarify: out.Clarify, Pending: out.Pending, Reported: out.ReportID != nil, Suggestions: out.Suggestions}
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
	out, err := h.service.Chat(r.Context(), userID, usecase.ChatInput{
		ConversationID: body.ConversationID, New: body.New, Text: body.Text, Page: body.Page,
		ClientErrors: body.ClientErrors, AppVersion: body.AppVersion, UserAgent: r.UserAgent(), Timezone: r.Header.Get("X-Timezone"),
	})
	if err != nil {
		return err
	}
	return httpx.WriteJSON(w, http.StatusOK, response(out))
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
		out = append(out, reportJSON{ID: rep.ID, UserID: rep.UserID, Kind: rep.Kind, Status: rep.Status, Title: rep.Title, Summary: rep.Summary, Context: rep.Context, CreatedAt: rep.CreatedAt, UpdatedAt: rep.UpdatedAt})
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
		return httpx.NewError(http.StatusTooManyRequests, "you have used all assistant messages for today; they renew at midnight UTC")
	case errors.Is(err, domain.ErrBusy):
		return httpx.NewError(http.StatusServiceUnavailable, "the assistant is busy right now; try again in a minute")
	}
	slog.Error("concierge failed", "err", err)
	return nil
}
