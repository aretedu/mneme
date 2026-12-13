package rest

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"uuid"

	"github.com/aretedu/mneme-cards/internal/plugins/domain"
	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/httpx"
)

type Listed struct {
	domain.Manifest

	Installed bool `json:"installed"`
}

type Plugins interface {
	Rows(ctx context.Context, userID uuid.UUID, query string) ([]Listed, error)
	SetInstalled(ctx context.Context, userID uuid.UUID, pluginID string, installed bool) error
}

var ErrUnknown = errors.New("plugin not found")

var pluginID = regexp.MustCompile(`^[a-z][a-z0-9-]{1,31}$`)

type Handler struct {
	plugins Plugins
}

func NewHandler(plugins Plugins) *Handler {
	return &Handler{plugins: plugins}
}

func (h *Handler) Routes(mux *http.ServeMux) {
	mux.Handle("GET /api/plugins", handle(h.list))
	mux.Handle("PUT /api/plugins/{id}/installed", handle(h.install))
}

func handle(fn httpx.HandlerFunc) http.Handler {
	return httpx.Handle(fn, func(err error) *httpx.Error {
		if errors.Is(err, ErrUnknown) {
			return httpx.NewError(http.StatusNotFound, ErrUnknown.Error())
		}

		return nil
	})
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	rows, err := h.plugins.Rows(r.Context(), userID, r.URL.Query().Get("q"))
	if err != nil {
		return err
	}

	if rows == nil {
		rows = []Listed{}
	}

	w.Header().Set("Cache-Control", "no-store")

	return httpx.WriteJSON(w, http.StatusOK, map[string]any{"plugins": rows})
}

func (h *Handler) install(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	id := r.PathValue("id")
	if !pluginID.MatchString(id) {
		return ErrUnknown
	}

	req, err := httpx.DecodeJSON[struct {
		Installed bool `json:"installed"`
	}](w, r, 1024)
	if err != nil {
		return err
	}

	if err := h.plugins.SetInstalled(r.Context(), userID, id, req.Installed); err != nil {
		return err
	}

	httpx.NoContent(w)

	return nil
}
