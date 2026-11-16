package rest

import (
	"net/http"

	"github.com/aretedu/mneme-cards/internal/plugins/domain"
	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/httpx"
)

type Handler struct {
	list func() []domain.Manifest
}

func NewHandler(list func() []domain.Manifest) *Handler {
	return &Handler{list: list}
}

func (h *Handler) Routes(mux *http.ServeMux) {
	mux.Handle("GET /api/plugins", httpx.Handle(h.plugins, func(error) *httpx.Error { return nil }))
}

func (h *Handler) plugins(w http.ResponseWriter, r *http.Request) error {
	if _, err := auth.RequireUserID(r.Context()); err != nil {
		return err
	}
	w.Header().Set("Cache-Control", "private, max-age=300")
	return httpx.WriteJSON(w, http.StatusOK, map[string]any{"plugins": h.list()})
}
