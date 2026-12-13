package grpc_test

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	usersv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/users/v1"
	grpcadapter "github.com/aretedu/mneme-users/internal/accounts/adapter/in/grpc"
	"github.com/aretedu/mneme-users/internal/accounts/domain"
	"github.com/aretedu/mneme-users/internal/accounts/usecase/mocks"
)

var created = time.Date(2026, 11, 11, 12, 0, 0, 0, time.UTC)

func TestGetUser(t *testing.T) {
	accounts := mocks.NewMockAccounts(t)
	srv := grpcadapter.NewServer(accounts)
	id := uuid.New()
	accounts.EXPECT().Get(mock.Anything, id).Return(domain.User{ID: id, DisplayName: "Ada", CreatedAt: created}, nil).Once()

	resp, err := srv.GetUser(context.Background(), &usersv1.GetUserRequest{Id: id.String()})

	require.NoError(t, err)
	require.Equal(t, id.String(), resp.GetUser().GetId())
	require.Equal(t, "Ada", resp.GetUser().GetDisplayName())
	require.True(t, created.Equal(resp.GetUser().GetCreatedAt().AsTime()))
}

func TestGetUserErrors(t *testing.T) {
	ctx := context.Background()

	t.Run("bad id", func(t *testing.T) {
		_, err := grpcadapter.NewServer(mocks.NewMockAccounts(t)).GetUser(ctx, &usersv1.GetUserRequest{Id: "nope"})

		require.Equal(t, codes.InvalidArgument, status.Code(err))
	})

	t.Run("not found", func(t *testing.T) {
		accounts := mocks.NewMockAccounts(t)
		id := uuid.New()
		accounts.EXPECT().Get(mock.Anything, id).Return(domain.User{}, domain.ErrNotFound).Once()

		_, err := grpcadapter.NewServer(accounts).GetUser(ctx, &usersv1.GetUserRequest{Id: id.String()})

		require.Equal(t, codes.NotFound, status.Code(err))
	})

	t.Run("internal", func(t *testing.T) {
		accounts := mocks.NewMockAccounts(t)
		id := uuid.New()
		accounts.EXPECT().Get(mock.Anything, id).Return(domain.User{}, errors.New("db down")).Once()

		_, err := grpcadapter.NewServer(accounts).GetUser(ctx, &usersv1.GetUserRequest{Id: id.String()})

		require.Equal(t, codes.Unknown, status.Code(err))
	})
}

func TestBatchGetUsers(t *testing.T) {
	accounts := mocks.NewMockAccounts(t)
	a, b := uuid.New(), uuid.New()
	accounts.EXPECT().BatchGet(mock.Anything, []uuid.UUID{a, b}).Return([]domain.User{{ID: a, DisplayName: "A"}, {ID: b, DisplayName: "B"}}, nil).Once()

	resp, err := grpcadapter.NewServer(accounts).BatchGetUsers(context.Background(), &usersv1.BatchGetUsersRequest{Ids: []string{a.String(), b.String()}})

	require.NoError(t, err)
	require.Len(t, resp.GetUsers(), 2)

	_, err = grpcadapter.NewServer(accounts).BatchGetUsers(context.Background(), &usersv1.BatchGetUsersRequest{Ids: []string{a.String(), ""}})
	require.Equal(t, codes.InvalidArgument, status.Code(err))
}
