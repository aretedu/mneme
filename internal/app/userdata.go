package app

import (
	"context"
	"log/slog"
	"uuid"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/aretedu/mneme-assistant/internal/concierge"
	"github.com/aretedu/mneme-assistant/internal/usage"
	assistantv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/assistant/v1"
)

type userData struct {
	assistantv1.UnimplementedUserDataServiceServer

	concierge *concierge.Module
	usage     *usage.Module
	events    eventEraser
}

type eventEraser interface {
	DeleteUser(ctx context.Context, userID uuid.UUID) (int64, error)
}

func (u userData) DeleteUserData(
	ctx context.Context, req *assistantv1.DeleteUserDataRequest,
) (*assistantv1.DeleteUserDataResponse, error) {
	owner, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "user id must be a uuid")
	}

	n, err := u.concierge.DeleteUserData(ctx, owner)
	if err != nil {
		return nil, err
	}

	spent, err := u.usage.DeleteUserData(ctx, owner)
	if err != nil {
		return nil, err
	}

	n += spent

	if u.events != nil {
		erased, err := u.events.DeleteUser(ctx, owner)
		if err != nil {
			return nil, err
		}

		n += int(erased)
	}

	slog.InfoContext(ctx, "user assistant data deleted", "user_id", owner.String(), "records", n)

	return &assistantv1.DeleteUserDataResponse{Records: int64(n)}, nil
}
