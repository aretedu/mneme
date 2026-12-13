package usecase_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/users/accounts/domain"
	"github.com/aretedu/mneme/internal/users/accounts/usecase"
	"github.com/aretedu/mneme/internal/users/accounts/usecase/mocks"
)

var (
	testTime = time.Date(2026, 11, 11, 12, 0, 0, 0, time.UTC)
	errBoom  = errors.New("boom")
)

func newService(t *testing.T) (*usecase.Service, *mocks.MockRepository) {
	t.Helper()
	repo := mocks.NewMockRepository(t)

	return usecase.NewService(repo, func() time.Time { return testTime }), repo
}

func googleProfile() domain.ExternalProfile {
	return domain.ExternalProfile{Provider: "google", Subject: "sub-1", Email: "ada@example.com", Name: "Ada"}
}

func existingUser() domain.User {
	return domain.User{ID: uuid.New(), DisplayName: "Ada", CreatedAt: testTime, UpdatedAt: testTime}
}

func TestSignInExistingIdentityTouchesIt(t *testing.T) {
	svc, repo := newService(t)
	user := existingUser()
	repo.EXPECT().FindByIdentity(mock.Anything, "google", "sub-1").Return(user, true, nil).Once()
	repo.EXPECT().TouchIdentity(mock.Anything, "google", "sub-1", "ada@example.com", testTime).Return(nil).Once()

	got, err := svc.SignIn(context.Background(), googleProfile())

	require.NoError(t, err)
	require.Equal(t, user, got)
	repo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
}

func TestSignInNewIdentityCreatesUser(t *testing.T) {
	svc, repo := newService(t)

	var (
		created domain.User
		linked  domain.Identity
	)
	repo.EXPECT().FindByIdentity(mock.Anything, "google", "sub-1").Return(domain.User{}, false, nil).Once()
	repo.EXPECT().Create(mock.Anything, mock.Anything, mock.Anything).
		Run(func(_ context.Context, u domain.User, i domain.Identity) { created, linked = u, i }).
		Return(nil).Once()

	got, err := svc.SignIn(context.Background(), googleProfile())

	require.NoError(t, err)
	require.Equal(t, created, got)
	require.NotEqual(t, uuid.Nil(), got.ID)
	require.Equal(t, "Ada", got.DisplayName)
	require.Equal(t, got.ID, linked.UserID)
	require.Equal(t, "sub-1", linked.Subject)
}

func TestSignInRaceReturnsTheWinner(t *testing.T) {
	svc, repo := newService(t)
	winner := existingUser()
	repo.EXPECT().FindByIdentity(mock.Anything, "google", "sub-1").Return(domain.User{}, false, nil).Once()
	repo.EXPECT().Create(mock.Anything, mock.Anything, mock.Anything).Return(domain.ErrConflict).Once()
	repo.EXPECT().FindByIdentity(mock.Anything, "google", "sub-1").Return(winner, true, nil).Once()

	got, err := svc.SignIn(context.Background(), googleProfile())

	require.NoError(t, err)
	require.Equal(t, winner, got)
}

func TestSignInFailures(t *testing.T) {
	t.Run("find", func(t *testing.T) {
		svc, repo := newService(t)
		repo.EXPECT().FindByIdentity(mock.Anything, "google", "sub-1").Return(domain.User{}, false, errBoom).Once()

		_, err := svc.SignIn(context.Background(), googleProfile())

		require.ErrorIs(t, err, errBoom)
	})

	t.Run("create", func(t *testing.T) {
		svc, repo := newService(t)
		repo.EXPECT().FindByIdentity(mock.Anything, "google", "sub-1").Return(domain.User{}, false, nil).Once()
		repo.EXPECT().Create(mock.Anything, mock.Anything, mock.Anything).Return(errBoom).Once()

		_, err := svc.SignIn(context.Background(), googleProfile())

		require.ErrorIs(t, err, errBoom)
	})

	t.Run("invalid profile", func(t *testing.T) {
		svc, repo := newService(t)
		p := googleProfile()
		p.Subject = ""
		repo.EXPECT().FindByIdentity(mock.Anything, "google", "").Return(domain.User{}, false, nil).Once()

		_, err := svc.SignIn(context.Background(), p)

		require.ErrorIs(t, err, domain.ErrInvalid)
	})
}

func TestBatchGet(t *testing.T) {
	ctx := context.Background()

	t.Run("empty", func(t *testing.T) {
		svc, _ := newService(t)

		got, err := svc.BatchGet(ctx, nil)

		require.NoError(t, err)
		require.NotNil(t, got)
	})

	t.Run("too many", func(t *testing.T) {
		svc, _ := newService(t)

		_, err := svc.BatchGet(ctx, make([]uuid.UUID, usecase.MaxBatch+1))

		require.EqualError(t, err, fmt.Sprintf("at most %d ids per request", usecase.MaxBatch))
	})

	t.Run("lists", func(t *testing.T) {
		svc, repo := newService(t)
		users := []domain.User{existingUser()}
		repo.EXPECT().List(mock.Anything, []uuid.UUID{users[0].ID}).Return(users, nil).Once()

		got, err := svc.BatchGet(ctx, []uuid.UUID{users[0].ID})

		require.NoError(t, err)
		require.Equal(t, users, got)
	})
}

func TestRename(t *testing.T) {
	svc, repo := newService(t)
	user := existingUser()
	repo.EXPECT().Get(mock.Anything, user.ID).Return(user, nil).Once()
	repo.EXPECT().Update(mock.Anything, mock.Anything).Return(nil).Once()

	got, err := svc.Rename(context.Background(), user.ID, " Countess ")

	require.NoError(t, err)
	require.Equal(t, "Countess", got.DisplayName)
}

func TestRenameInvalidIsNotStored(t *testing.T) {
	svc, repo := newService(t)
	user := existingUser()
	repo.EXPECT().Get(mock.Anything, user.ID).Return(user, nil).Once()

	_, err := svc.Rename(context.Background(), user.ID, "")

	require.ErrorIs(t, err, domain.ErrInvalid)
	repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
}

func TestDeleteRunsHooksFirst(t *testing.T) {
	svc, repo := newService(t)
	user := existingUser()

	var calls []string
	svc.OnDelete(func(_ context.Context, id uuid.UUID) error {
		require.Equal(t, user.ID, id)
		calls = append(calls, "hook")

		return nil
	})
	repo.EXPECT().Get(mock.Anything, user.ID).Return(user, nil).Once()
	repo.EXPECT().Delete(mock.Anything, user.ID).
		Run(func(context.Context, uuid.UUID) { calls = append(calls, "delete") }).
		Return(nil).Once()

	require.NoError(t, svc.Delete(context.Background(), user.ID))
	require.Equal(t, []string{"hook", "delete"}, calls)
}

func TestDeleteHookFailureKeepsUser(t *testing.T) {
	svc, repo := newService(t)
	user := existingUser()
	svc.OnDelete(func(context.Context, uuid.UUID) error { return errBoom })
	repo.EXPECT().Get(mock.Anything, user.ID).Return(user, nil).Once()

	err := svc.Delete(context.Background(), user.ID)

	require.ErrorIs(t, err, errBoom)
	repo.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
}

func TestDeleteUnknownUser(t *testing.T) {
	svc, repo := newService(t)
	id := uuid.New()
	repo.EXPECT().Get(mock.Anything, id).Return(domain.User{}, domain.ErrNotFound).Once()

	require.ErrorIs(t, svc.Delete(context.Background(), id), domain.ErrNotFound)
}

func TestSignInRefusesBlockedUser(t *testing.T) {
	svc, repo := newService(t)
	user := existingUser()
	blockedAt := testTime
	user.BlockedAt = &blockedAt
	repo.EXPECT().FindByIdentity(mock.Anything, "google", "sub-1").Return(user, true, nil).Once()

	_, err := svc.SignIn(context.Background(), googleProfile())

	require.ErrorIs(t, err, domain.ErrBlocked)
	repo.AssertNotCalled(t, "TouchIdentity", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestBlockNeedsReason(t *testing.T) {
	svc, _ := newService(t)

	require.ErrorIs(t, svc.Block(context.Background(), uuid.New(), "  "), domain.ErrInvalid)
}

func TestBlockAndUnblock(t *testing.T) {
	svc, repo := newService(t)
	id := uuid.New()
	repo.EXPECT().SetBlocked(mock.Anything, id, &testTime, "spam bot", testTime).Return(nil).Once()
	repo.EXPECT().SetBlocked(mock.Anything, id, (*time.Time)(nil), "", testTime).Return(nil).Once()

	require.NoError(t, svc.Block(context.Background(), id, " spam   bot "))
	require.NoError(t, svc.Unblock(context.Background(), id))
}

func TestSetRoleRejectsUnknownRole(t *testing.T) {
	svc, _ := newService(t)

	require.ErrorIs(t, svc.SetRole(context.Background(), uuid.New(), "root"), domain.ErrInvalid)
}

func TestResolveByEmail(t *testing.T) {
	ctx := context.Background()

	t.Run("one match", func(t *testing.T) {
		svc, repo := newService(t)
		user := existingUser()
		repo.EXPECT().FindIDsByEmail(mock.Anything, "ada@example.com").Return([]uuid.UUID{user.ID}, nil).Once()
		repo.EXPECT().Get(mock.Anything, user.ID).Return(user, nil).Once()

		got, err := svc.Resolve(ctx, " ada@example.com ")

		require.NoError(t, err)
		require.Equal(t, user, got)
	})

	t.Run("no match", func(t *testing.T) {
		svc, repo := newService(t)
		repo.EXPECT().FindIDsByEmail(mock.Anything, "x@example.com").Return([]uuid.UUID{}, nil).Once()

		_, err := svc.Resolve(ctx, "x@example.com")

		require.ErrorIs(t, err, domain.ErrNotFound)
	})

	t.Run("ambiguous", func(t *testing.T) {
		svc, repo := newService(t)
		repo.EXPECT().FindIDsByEmail(mock.Anything, "x@example.com").Return([]uuid.UUID{uuid.New(), uuid.New()}, nil).Once()

		_, err := svc.Resolve(ctx, "x@example.com")

		require.ErrorIs(t, err, domain.ErrInvalid)
	})
}

func TestSearchClampsLimit(t *testing.T) {
	svc, repo := newService(t)
	user := existingUser()
	repo.EXPECT().Search(mock.Anything, "ada", usecase.MaxSearchLimit, 0).Return([]domain.User{user}, int64(1), nil).Once()
	repo.EXPECT().Identities(mock.Anything, []uuid.UUID{user.ID}).
		Return([]domain.Identity{{UserID: user.ID, Email: "ada@example.com"}}, nil).Once()

	page, err := svc.Search(context.Background(), " ada ", 1000, -5)

	require.NoError(t, err)
	require.EqualValues(t, 1, page.Total)
	require.Len(t, page.Identities[user.ID], 1)
}
