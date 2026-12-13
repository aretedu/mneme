package grpc

import (
	"context"
	"errors"
	"uuid"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	usersv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/users/v1"
	"github.com/aretedu/mneme-users/internal/accounts/domain"
	"github.com/aretedu/mneme-users/internal/accounts/usecase"
)

type Server struct {
	usersv1.UnimplementedUserServiceServer

	accounts usecase.Accounts
}

func NewServer(accounts usecase.Accounts) *Server {
	return &Server{accounts: accounts}
}

func (s *Server) GetUser(ctx context.Context, req *usersv1.GetUserRequest) (*usersv1.GetUserResponse, error) {
	id, err := parseID(req.GetId())
	if err != nil {
		return nil, err
	}

	user, err := s.accounts.Get(ctx, id)
	if err != nil {
		return nil, toStatus(err)
	}

	return &usersv1.GetUserResponse{User: toProto(user)}, nil
}

func (s *Server) BatchGetUsers(
	ctx context.Context, req *usersv1.BatchGetUsersRequest,
) (*usersv1.BatchGetUsersResponse, error) {
	ids := make([]uuid.UUID, 0, len(req.GetIds()))
	for _, raw := range req.GetIds() {
		id, err := parseID(raw)
		if err != nil {
			return nil, err
		}

		ids = append(ids, id)
	}

	users, err := s.accounts.BatchGet(ctx, ids)
	if err != nil {
		return nil, toStatus(err)
	}

	out := make([]*usersv1.User, 0, len(users))
	for _, user := range users {
		out = append(out, toProto(user))
	}

	return &usersv1.BatchGetUsersResponse{Users: out}, nil
}

func parseID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil() {
		return uuid.UUID{}, status.Errorf(codes.InvalidArgument, "invalid user id %q", raw)
	}

	return id, nil
}

func toStatus(err error) error {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, domain.ErrInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, err.Error())
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, err.Error())
	default:
		return err
	}
}

func toProto(user domain.User) *usersv1.User {
	return &usersv1.User{
		Id:          user.ID.String(),
		DisplayName: user.DisplayName,
		AvatarUrl:   user.AvatarURL,
		CreatedAt:   timestamppb.New(user.CreatedAt),
	}
}
