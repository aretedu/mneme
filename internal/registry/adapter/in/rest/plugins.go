package rest

import (
	"net/http"

	"github.com/aretedu/mneme-cards/internal/registry/usecase"
	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/httpx"
)

type PluginsHandler struct {
	plugins usecase.Plugins
}

func NewPluginsHandler(plugins usecase.Plugins) *PluginsHandler {
	return &PluginsHandler{plugins: plugins}
}

type pluginResponse struct {
	ID          string   `json:"id"`
	Version     int      `json:"version"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Author      string   `json:"author"`
	Builtin     bool     `json:"builtin"`
	Placements  []string `json:"placements"`
}

func (h *PluginsHandler) Routes(mux *http.ServeMux) {
	mux.Handle("GET /api/registry/plugins", handle(h.list))
}

func (h *PluginsHandler) list(w http.ResponseWriter, r *http.Request) error {
	if _, err := auth.RequireUserID(r.Context()); err != nil {
		return err
	}
	list := h.plugins.Published()
	out := make([]pluginResponse, 0, len(list))
	for _, p := range list {
		out = append(out, pluginResponse{ID: p.ID, Version: p.Version, Name: p.Name, Description: p.Description, Author: p.Author, Builtin: p.Builtin, Placements: p.Placements})
	}
	return httpx.WriteJSON(w, http.StatusOK, map[string]any{"plugins": out})
}
