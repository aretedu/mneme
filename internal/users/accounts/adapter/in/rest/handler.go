package rest

import (
	"errors"
	"net/http"
	"time"
	"uuid"

	"github.com/aretedu/mneme/internal/users/accounts/config"
	"github.com/aretedu/mneme/internal/users/accounts/domain"
	"github.com/aretedu/mneme/internal/users/accounts/usecase"
	"github.com/aretedu/mneme/kit/auth"
	"github.com/aretedu/mneme/kit/httpx"
)

type Handler struct {
	accounts     usecase.Accounts
	maxBodyBytes int64
}

func NewHandler(accounts usecase.Accounts, cfg config.Config) *Handler {
	return &Handler{accounts: accounts, maxBodyBytes: cfg.MaxBodyBytes}
}

type Router interface {
	Handle(pattern string, handler http.Handler)
}

func (h *Handler) Routes(mux Router) {
	mux.Handle("GET /api/users/me", handle(h.me))
	mux.Handle("PATCH /api/users/me", handle(h.rename))
	mux.Handle("DELETE /api/users/me", handle(h.remove))
}

func handle(fn httpx.HandlerFunc) http.Handler {
	return httpx.Handle(fn, mapError)
}

type userResponse struct {
	ID          uuid.UUID `json:"id"`
	DisplayName string    `json:"displayName"`
	AvatarURL   string    `json:"avatarUrl"`
	CreatedAt   time.Time `json:"createdAt"`
	Role        string    `json:"role"`
}

type renameRequest struct {
	DisplayName string `json:"displayName"`
}

func toResponse(user domain.User) userResponse {
	return userResponse{
		ID: user.ID, DisplayName: user.DisplayName, AvatarURL: user.AvatarURL, CreatedAt: user.CreatedAt,
		Role: string(user.Role),
	}
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	user, err := h.accounts.Get(r.Context(), userID)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toResponse(user))
}

func (h *Handler) rename(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	req, err := httpx.DecodeJSON[renameRequest](w, r, h.maxBodyBytes)
	if err != nil {
		return err
	}

	user, err := h.accounts.Rename(r.Context(), userID, req.DisplayName)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toResponse(user))
}

func (h *Handler) remove(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	if err := h.accounts.Delete(r.Context(), userID); err != nil {
		return err
	}

	httpx.NoContent(w)

	return nil
}

func mapError(err error) *httpx.Error {
	if errors.Is(err, domain.ErrNotFound) {
		return httpx.NewError(http.StatusNotFound, domain.ErrNotFound.Error())
	}

	if validation, ok := errors.AsType[*domain.ValidationError](err); ok {
		return httpx.NewError(http.StatusUnprocessableEntity, validation.Message)
	}

	return nil
}
