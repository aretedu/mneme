package rest

import (
	"net/http"
	"time"

	"github.com/aretedu/mneme/internal/assistant/usage/usecase"
	"github.com/aretedu/mneme/kit/auth"
	"github.com/aretedu/mneme/kit/httpx"
)

type Router interface {
	Handle(pattern string, handler http.Handler)
}

type Handler struct {
	service *usecase.Service
}

func NewHandler(service *usecase.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Routes(mux Router) {
	mux.Handle("GET /api/assistant/usage", httpx.Handle(h.usage, nil))
}

type usageResponse struct {
	Percent   int       `json:"percent"`
	Exhausted bool      `json:"exhausted"`
	ResetsAt  time.Time `json:"resetsAt"`
}

func (h *Handler) usage(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	status, err := h.service.Status(r.Context(), userID)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, usageResponse{
		Percent: status.Percent, Exhausted: status.Exhausted,
		ResetsAt: status.ResetsAt,
	})
}
