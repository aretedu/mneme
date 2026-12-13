package audit

import (
	"context"
	"net/http"
	"uuid"

	"github.com/aretedu/mneme/kit/httpx"
)

func AgentHeader(header string) httpx.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if id, err := uuid.Parse(r.Header.Get(header)); err == nil && id != uuid.Nil() {
				r = r.WithContext(WithActor(r.Context(), Actor{Type: ActorAgent, ID: id.String()}))
			}

			next.ServeHTTP(w, r)
		})
	}
}

func AsAdmin(ctx context.Context, adminID uuid.UUID) context.Context {
	return WithActor(ctx, Actor{Type: ActorAdmin, ID: adminID.String()})
}
