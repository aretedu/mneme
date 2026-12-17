package auth

import (
	"context"
	"log/slog"
	"net/http"
	"uuid"

	"github.com/aretedu/mneme/kit/httpx"
	"github.com/aretedu/mneme/kit/logging"
)

type ctxKey struct{}

func WithUserID(ctx context.Context, id uuid.UUID) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}

func UserID(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(ctxKey{}).(uuid.UUID)
	if !ok || id == uuid.Nil() {
		return uuid.UUID{}, false
	}

	return id, true
}

func RequireUserID(ctx context.Context) (uuid.UUID, error) {
	id, ok := UserID(ctx)
	if !ok {
		return uuid.UUID{}, Unauthenticated()
	}

	return id, nil
}

func Unauthenticated() *httpx.Error {
	return httpx.NewError(http.StatusUnauthorized, "authentication required")
}

func TrustedHeader(header string) httpx.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id, err := uuid.Parse(r.Header.Get(header))
			if err != nil || id == uuid.Nil() {
				httpx.WriteError(w, r, Unauthenticated(), nil)
				return
			}

			logging.Annotate(r.Context(), slog.String("user_id", id.String()))
			next.ServeHTTP(w, r.WithContext(WithUserID(r.Context(), id)))
		})
	}
}

func OptionalHeader(header string) httpx.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id, err := uuid.Parse(r.Header.Get(header))
			if err != nil || id == uuid.Nil() {
				next.ServeHTTP(w, r)
				return
			}

			logging.Annotate(r.Context(), slog.String("user_id", id.String()))
			next.ServeHTTP(w, r.WithContext(WithUserID(r.Context(), id)))
		})
	}
}
