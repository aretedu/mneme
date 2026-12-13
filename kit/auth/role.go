package auth

import (
	"context"
	"net/http"

	"github.com/aretedu/mneme/kit/httpx"
)

const (
	RoleUser  = "user"
	RoleAdmin = "admin"
)

type roleKey struct{}

func WithRole(ctx context.Context, role string) context.Context {
	return context.WithValue(ctx, roleKey{}, role)
}

func Role(ctx context.Context) string {
	if role, ok := ctx.Value(roleKey{}).(string); ok && role != "" {
		return role
	}

	return RoleUser
}

func IsAdmin(ctx context.Context) bool {
	return Role(ctx) == RoleAdmin
}

func Forbidden() *httpx.Error {
	return httpx.NewError(http.StatusForbidden, "forbidden")
}

func TrustedRole(header string) httpx.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role := RoleUser
			if r.Header.Get(header) == RoleAdmin {
				role = RoleAdmin
			}

			next.ServeHTTP(w, r.WithContext(WithRole(r.Context(), role)))
		})
	}
}

func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !IsAdmin(r.Context()) {
			httpx.WriteError(w, r, Forbidden(), nil)
			return
		}

		next.ServeHTTP(w, r)
	})
}
