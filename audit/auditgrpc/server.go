package auditgrpc

import (
	"context"
	"encoding/json"
	"errors"
	"uuid"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	auditv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/audit/v1"
	"github.com/aretedu/mneme-kit/audit"
)

type Lister interface {
	List(ctx context.Context, q audit.Query) ([]audit.Event, error)
}

type Server struct {
	auditv1.UnimplementedAuditServiceServer

	events Lister
}

func Register(srv *grpc.Server, events Lister) {
	auditv1.RegisterAuditServiceServer(srv, &Server{events: events})
}

func (s *Server) ListEvents(ctx context.Context, req *auditv1.ListEventsRequest) (*auditv1.ListEventsResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil || userID == uuid.Nil() {
		return nil, status.Errorf(codes.InvalidArgument, "invalid user id %q", req.GetUserId())
	}

	q := audit.Query{UserID: userID, Kinds: req.GetKinds(), Limit: int(req.GetLimit())}

	if req.GetBefore() != nil {
		q.Before = req.GetBefore().AsTime()
	}

	if req.GetBeforeId() != "" {
		if q.BeforeID, err = uuid.Parse(req.GetBeforeId()); err != nil {
			return nil, status.Errorf(codes.InvalidArgument, "invalid before id %q", req.GetBeforeId())
		}
	}

	events, err := s.events.List(ctx, q)
	if errors.Is(err, audit.ErrInvalidQuery) {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err != nil {
		return nil, err
	}

	out := make([]*auditv1.Event, 0, len(events))
	for _, e := range events {
		out = append(out, ToProto(e))
	}

	return &auditv1.ListEventsResponse{Events: out}, nil
}

func ToProto(e audit.Event) *auditv1.Event {
	data := []byte("{}")

	if len(e.Data) > 0 {
		if encoded, err := json.Marshal(e.Data); err == nil {
			data = encoded
		}
	}

	return &auditv1.Event{
		Id:          e.ID.String(),
		UserId:      e.UserID.String(),
		At:          timestamppb.New(e.At),
		Service:     e.Service,
		Kind:        e.Kind,
		ActorType:   string(e.Actor.Type),
		ActorId:     e.Actor.ID,
		SubjectType: e.Subject.Type,
		SubjectId:   e.Subject.ID,
		DataJson:    string(data),
	}
}
