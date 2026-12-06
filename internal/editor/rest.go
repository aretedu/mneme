package editor

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/httpx"
)

type Router interface {
	Handle(pattern string, handler http.Handler)
}

type Handler struct {
	service *Service
	maxBody int64
}

func NewHandler(service *Service, maxBody int64) *Handler {
	return &Handler{service: service, maxBody: maxBody}
}

func (h *Handler) Routes(mux Router) {
	mux.Handle("GET /api/assistant/status", httpx.Handle(h.status, mapError))
	mux.Handle("POST /api/assistant/editor", httpx.Handle(h.ask, mapError))
}

type statusResponse struct {
	Enabled   bool   `json:"enabled"`
	Provider  string `json:"provider,omitempty"`
	Remaining int    `json:"remaining"`
	Daily     int    `json:"daily"`
}

func (h *Handler) status(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}
	return httpx.WriteJSON(w, http.StatusOK, statusResponse{Enabled: h.service.Enabled(), Provider: h.service.Provider(), Remaining: h.service.Remaining(r.Context(), userID), Daily: h.service.Daily(r.Context(), userID)})
}

type messageBody struct {
	Role string `json:"role"`
	Text string `json:"text"`
}

type askRequest struct {
	Mode     string        `json:"mode"`
	Document string        `json:"document"`
	Messages []messageBody `json:"messages"`
}

type askResponse struct {
	Reply     string  `json:"reply"`
	Document  *string `json:"document"`
	Remaining int     `json:"remaining"`
}

func (h *Handler) ask(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}
	body, err := httpx.DecodeJSON[askRequest](w, r, h.maxBody)
	if err != nil {
		return err
	}
	req := Request{Mode: Mode(body.Mode), Document: body.Document}
	for _, m := range body.Messages {
		req.Messages = append(req.Messages, Message{Role: Role(m.Role), Text: m.Text})
	}
	answer, err := h.service.Ask(r.Context(), userID, req)
	if err != nil {
		return err
	}
	resp := askResponse{Reply: answer.Reply, Remaining: h.service.Remaining(r.Context(), userID)}
	if answer.Document != "" {
		resp.Document = &answer.Document
	}
	return httpx.WriteJSON(w, http.StatusOK, resp)
}

func mapError(err error) *httpx.Error {
	if validation, ok := errors.AsType[*ValidationError](err); ok {
		return httpx.NewError(http.StatusUnprocessableEntity, validation.Message)
	}
	switch {
	case errors.Is(err, ErrDisabled):
		return httpx.NewError(http.StatusServiceUnavailable, ErrDisabled.Error())
	case errors.Is(err, ErrDailyLimit):
		return httpx.NewError(http.StatusTooManyRequests, ErrDailyLimit.Error())
	case errors.Is(err, ErrBusy):
		return httpx.NewError(http.StatusServiceUnavailable, ErrBusy.Error())
	case errors.Is(err, ErrModel):
		return httpx.NewError(http.StatusBadGateway, ErrModel.Error())
	}
	slog.Error("editor assistant failed", "err", err)
	return nil
}
