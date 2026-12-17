package rest

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
	"uuid"

	"github.com/aretedu/mneme/internal/users/identity/domain"
	"github.com/aretedu/mneme/internal/users/identity/usecase"
	"github.com/aretedu/mneme/kit/httpx"
)

type Sessions interface {
	Begin(ctx context.Context, returnTo string) (string, error)
	Complete(ctx context.Context, state, code string) (usecase.Completed, error)
	Authenticate(ctx context.Context, token string) (uuid.UUID, time.Time, error)
	Authorize(ctx context.Context, token string) (usecase.Principal, error)
	Logout(ctx context.Context, token string) error
}

type Options struct {
	Provider     string
	PublicOrigin string
	CookieName   string
	CookieSecure bool
	UserHeader   string
	RoleHeader   string
}

type Handler struct {
	sessions Sessions
	opts     Options
}

func NewHandler(sessions Sessions, opts Options) *Handler {
	opts.PublicOrigin = strings.TrimRight(opts.PublicOrigin, "/")
	return &Handler{sessions: sessions, opts: opts}
}

func (h *Handler) Routes(mux *http.ServeMux) {
	mux.Handle("GET /auth/"+h.opts.Provider+"/login", handle(h.login))
	mux.Handle("GET /auth/"+h.opts.Provider+"/callback", http.HandlerFunc(h.callback))
	mux.Handle("POST /auth/logout", handle(h.logout))
	mux.Handle("GET /auth/status", handle(h.status))
	mux.Handle("GET /auth/session", handle(h.session))
	mux.Handle("GET /auth/admin", handle(h.admin))
	mux.Handle("GET /auth/visitor", handle(h.visitor))
}

const adminRole = "admin"

func handle(fn httpx.HandlerFunc) http.Handler {
	return httpx.Handle(fn, mapError)
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) error {
	target, err := h.sessions.Begin(r.Context(), r.URL.Query().Get("return_to"))
	if err != nil {
		return err
	}

	http.Redirect(w, r, target, http.StatusFound)

	return nil
}

func (h *Handler) callback(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	if query.Get("error") != "" {
		h.redirectWithError(w, r, "cancelled")
		return
	}

	done, err := h.sessions.Complete(r.Context(), query.Get("state"), query.Get("code"))
	switch {
	case errors.Is(err, domain.ErrLoginExpired):
		h.redirectWithError(w, r, "expired")
		return
	case errors.Is(err, domain.ErrLoginRejected):
		slog.WarnContext(r.Context(), "sign-in rejected", "err", err)
		h.redirectWithError(w, r, "rejected")

		return
	case err != nil:
		slog.ErrorContext(r.Context(), "sign-in failed", "err", err)
		h.redirectWithError(w, r, "failed")

		return
	}

	h.setCookie(w, done.Token, done.ExpiresAt)
	http.Redirect(w, r, h.opts.PublicOrigin+domain.SafeReturnTo(done.ReturnTo), http.StatusFound)
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) error {
	if err := h.sessions.Logout(r.Context(), h.token(r)); err != nil {
		return err
	}

	h.clearCookie(w)
	httpx.NoContent(w)

	return nil
}

type statusResponse struct {
	Authenticated bool       `json:"authenticated"`
	UserID        *uuid.UUID `json:"userId,omitempty"`
	ExpiresAt     *time.Time `json:"expiresAt,omitempty"`
}

func (h *Handler) status(w http.ResponseWriter, r *http.Request) error {
	token := h.token(r)

	userID, expiresAt, err := h.sessions.Authenticate(r.Context(), token)
	if errors.Is(err, domain.ErrUnauthenticated) {
		if token != "" {
			h.clearCookie(w)
		}

		return httpx.WriteJSON(w, http.StatusOK, statusResponse{})
	}

	if err != nil {
		return err
	}

	h.setCookie(w, token, expiresAt)

	return httpx.WriteJSON(w, http.StatusOK, statusResponse{
		Authenticated: true, UserID: &userID, ExpiresAt: &expiresAt,
	})
}

func (h *Handler) session(w http.ResponseWriter, r *http.Request) error {
	principal, err := h.authorize(r)
	if err != nil {
		return err
	}

	h.writePrincipal(w, principal)

	return nil
}

func (h *Handler) admin(w http.ResponseWriter, r *http.Request) error {
	principal, err := h.authorize(r)
	if err != nil {
		return err
	}

	if principal.Role != adminRole {
		return httpx.NewError(http.StatusForbidden, "admin role required")
	}

	h.writePrincipal(w, principal)

	return nil
}

func (h *Handler) visitor(w http.ResponseWriter, r *http.Request) error {
	principal, err := h.authorize(r)
	if herr, ok := errors.AsType[*httpx.Error](err); ok && herr.Status == http.StatusForbidden {
		return err
	}

	if err != nil {
		if !errors.Is(err, domain.ErrUnauthenticated) {
			slog.WarnContext(r.Context(), "visitor session not checked", "err", err)
		}

		httpx.NoContent(w)

		return nil
	}

	h.writePrincipal(w, principal)

	return nil
}

func (h *Handler) authorize(r *http.Request) (usecase.Principal, error) {
	method := r.Header.Get("X-Forwarded-Method")
	if method == "" {
		method = r.Method
	}

	if !safeMethod(method) {
		if origin := r.Header.Get("Origin"); origin != "" && origin != h.opts.PublicOrigin {
			return usecase.Principal{}, httpx.NewError(http.StatusForbidden, "origin not allowed")
		}
	}

	return h.sessions.Authorize(r.Context(), h.token(r))
}

func (h *Handler) writePrincipal(w http.ResponseWriter, principal usecase.Principal) {
	w.Header().Set(h.opts.UserHeader, principal.UserID.String())

	if h.opts.RoleHeader != "" {
		w.Header().Set(h.opts.RoleHeader, principal.Role)
	}

	httpx.NoContent(w)
}

func (h *Handler) token(r *http.Request) string {
	cookie, err := r.Cookie(h.opts.CookieName)
	if err != nil {
		return ""
	}

	return cookie.Value
}

func (h *Handler) setCookie(w http.ResponseWriter, token string, expiresAt time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     h.opts.CookieName,
		Value:    token,
		Path:     "/",
		Expires:  expiresAt,
		HttpOnly: true,
		Secure:   h.opts.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *Handler) clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     h.opts.CookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.opts.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *Handler) redirectWithError(w http.ResponseWriter, r *http.Request, reason string) {
	http.Redirect(w, r, h.opts.PublicOrigin+"/?auth_error="+url.QueryEscape(reason), http.StatusFound)
}

func safeMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	}

	return false
}

func mapError(err error) *httpx.Error {
	if errors.Is(err, domain.ErrUnauthenticated) {
		return httpx.NewError(http.StatusUnauthorized, domain.ErrUnauthenticated.Error())
	}

	return nil
}
