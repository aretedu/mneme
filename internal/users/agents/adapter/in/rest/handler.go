package rest

import (
	"context"
	"errors"
	"net/http"
	"time"
	"uuid"

	"github.com/aretedu/mneme/internal/users/agents/domain"
	"github.com/aretedu/mneme/internal/users/agents/usecase"
	"github.com/aretedu/mneme/kit/auth"
	"github.com/aretedu/mneme/kit/httpx"
)

type Access interface {
	Pending(ctx context.Context, id string) (usecase.Pending, error)
	Decide(ctx context.Context, userID uuid.UUID, id string, approve bool, scope domain.Scope) (string, error)
	CreatePersonal(ctx context.Context, userID uuid.UUID, name string, scope domain.Scope) (usecase.CreatedToken, error)
	List(ctx context.Context, userID uuid.UUID) ([]domain.Token, error)
	Delete(ctx context.Context, userID, id uuid.UUID) error
}

type Handler struct {
	access  Access
	maxBody int64
}

func NewHandler(access Access, maxBody int64) *Handler {
	return &Handler{access: access, maxBody: maxBody}
}

type Router interface {
	Handle(pattern string, handler http.Handler)
}

func (h *Handler) Routes(mux Router) {
	mux.Handle("GET /api/users/connect/{id}", handle(h.pending))
	mux.Handle("POST /api/users/connect/{id}", handle(h.decide))
	mux.Handle("GET /api/users/agent-tokens", handle(h.list))
	mux.Handle("POST /api/users/agent-tokens", handle(h.create))
	mux.Handle("DELETE /api/users/agent-tokens/{id}", handle(h.remove))
}

func handle(fn httpx.HandlerFunc) http.Handler {
	return httpx.Handle(fn, mapError)
}

type pendingResponse struct {
	ID           string    `json:"id"`
	ClientName   string    `json:"clientName"`
	RedirectHost string    `json:"redirectHost"`
	Scope        string    `json:"scope"`
	ExpiresAt    time.Time `json:"expiresAt"`
}

func (h *Handler) pending(w http.ResponseWriter, r *http.Request) error {
	if _, err := auth.RequireUserID(r.Context()); err != nil {
		return err
	}

	p, err := h.access.Pending(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}

	w.Header().Set("Cache-Control", "no-store")

	return httpx.WriteJSON(w, http.StatusOK, pendingResponse{
		ID: p.ID, ClientName: p.ClientName, RedirectHost: p.RedirectHost,
		Scope: string(p.Scope), ExpiresAt: p.ExpiresAt,
	})
}

type decideRequest struct {
	Approve bool   `json:"approve"`
	Scope   string `json:"scope"`
}

type decideResponse struct {
	Redirect string `json:"redirect"`
}

func (h *Handler) decide(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	req, err := httpx.DecodeJSON[decideRequest](w, r, h.maxBody)
	if err != nil {
		return err
	}

	scope := domain.ScopeRead
	if req.Approve {
		if scope, err = domain.ParseScope(req.Scope); err != nil {
			return err
		}
	}

	redirect, err := h.access.Decide(r.Context(), userID, r.PathValue("id"), req.Approve, scope)
	if err != nil {
		return err
	}

	w.Header().Set("Cache-Control", "no-store")

	return httpx.WriteJSON(w, http.StatusOK, decideResponse{Redirect: redirect})
}

type tokenItem struct {
	ID         uuid.UUID  `json:"id"`
	Kind       string     `json:"kind"`
	Name       string     `json:"name"`
	Scope      string     `json:"scope"`
	Prefix     string     `json:"prefix"`
	CreatedAt  time.Time  `json:"createdAt"`
	LastUsedAt *time.Time `json:"lastUsedAt"`
	ExpiresAt  *time.Time `json:"expiresAt"`
}

func toItem(t domain.Token) tokenItem {
	item := tokenItem{
		ID: t.ID, Kind: string(t.Kind), Name: t.Name, Scope: string(t.Scope), Prefix: t.Prefix,
		CreatedAt: t.CreatedAt, LastUsedAt: t.LastUsedAt,
	}
	if t.Kind == domain.OAuth {
		item.ExpiresAt = t.RefreshExpiresAt
	}

	return item
}

type listResponse struct {
	Tokens []tokenItem `json:"tokens"`
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	tokens, err := h.access.List(r.Context(), userID)
	if err != nil {
		return err
	}

	out := make([]tokenItem, 0, len(tokens))
	for _, t := range tokens {
		out = append(out, toItem(t))
	}

	return httpx.WriteJSON(w, http.StatusOK, listResponse{Tokens: out})
}

type createRequest struct {
	Name  string `json:"name"`
	Scope string `json:"scope"`
}

type createResponse struct {
	Secret string    `json:"secret"`
	Token  tokenItem `json:"token"`
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	req, err := httpx.DecodeJSON[createRequest](w, r, h.maxBody)
	if err != nil {
		return err
	}

	scope, err := domain.ParseScope(req.Scope)
	if err != nil {
		return err
	}

	created, err := h.access.CreatePersonal(r.Context(), userID, req.Name, scope)
	if err != nil {
		return err
	}

	w.Header().Set("Cache-Control", "no-store")

	return httpx.WriteJSON(w, http.StatusCreated, createResponse{Secret: created.Secret, Token: toItem(created.Token)})
}

func (h *Handler) remove(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	id, ok := httpx.PathUUID(r, "id")
	if !ok {
		return domain.ErrNotFound
	}

	if err := h.access.Delete(r.Context(), userID, id); err != nil {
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
		return httpx.NewError(http.StatusNotFound, "not found or expired")
	case errors.Is(err, domain.ErrTooMany):
		return httpx.NewError(http.StatusConflict, domain.ErrTooMany.Error())
	}

	return nil
}
