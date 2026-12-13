package audit

import (
	"context"
	"net/http"
	"strings"
	"uuid"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	"github.com/aretedu/mneme-kit/httpx"
)

const ActorMetadataKey = "x-audit-actor"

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

func OutgoingActor(ctx context.Context, actor Actor) context.Context {
	return metadata.AppendToOutgoingContext(ctx, ActorMetadataKey, string(actor.Type)+":"+actor.ID)
}

func OutgoingAdmin(ctx context.Context, adminID uuid.UUID) context.Context {
	return OutgoingActor(ctx, Actor{Type: ActorAdmin, ID: adminID.String()})
}

func ActorFromIncoming(ctx context.Context) (Actor, bool) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return Actor{}, false
	}

	values := md.Get(ActorMetadataKey)
	if len(values) != 1 {
		return Actor{}, false
	}

	kind, id, _ := strings.Cut(values[0], ":")
	if len(id) > 64 {
		return Actor{}, false
	}

	switch ActorType(kind) {
	case ActorAdmin:
		if parsed, err := uuid.Parse(id); err != nil || parsed == uuid.Nil() {
			return Actor{}, false
		}
	case ActorAgent, ActorSystem:
	default:
		return Actor{}, false
	}

	return Actor{Type: ActorType(kind), ID: id}, true
}

func UnaryActor(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	if actor, ok := ActorFromIncoming(ctx); ok {
		ctx = WithActor(ctx, actor)
	}

	return handler(ctx, req)
}

func StreamActor(srv any, stream grpc.ServerStream, _ *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	if actor, ok := ActorFromIncoming(stream.Context()); ok {
		return handler(srv, &actorStream{ServerStream: stream, ctx: WithActor(stream.Context(), actor)})
	}

	return handler(srv, stream)
}

type actorStream struct {
	grpc.ServerStream

	ctx context.Context
}

func (s *actorStream) Context() context.Context {
	return s.ctx
}
