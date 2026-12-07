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

	"github.com/aretedu/mneme-users/internal/identity/domain"
	"github.com/aretedu/mneme-users/internal/identity/usecase"
	"github.com/aretedu/mneme-users/internal/identity/usecase/mocks"
)

var (
	testTime = time.Date(2026, 11, 11, 12, 0, 0, 0, time.UTC)
	errBoom  = errors.New("boom")
	settings = usecase.Settings{SessionTTL: 30 * 24 * time.Hour, RenewAfter: time.Hour, LoginTTL: 10 * time.Minute}
)

type fixture struct {
	svc      *usecase.Service
	repo     *mocks.MockRepository
	provider *mocks.MockProvider
	accounts *mocks.MockAccounts
	now      *time.Time
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	repo := mocks.NewMockRepository(t)
	provider := mocks.NewMockProvider(t)
	provider.EXPECT().Name().Return("google").Maybe()
	accounts := mocks.NewMockAccounts(t)
	now := testTime
	n := 0
	secret := func() string {
		n++
		return fmt.Sprintf("secret%02d", n)
	}
	svc := usecase.NewService(repo, provider, accounts, func() time.Time { return now }, secret, settings)

	return fixture{svc: svc, repo: repo, provider: provider, accounts: accounts, now: &now}
}

func TestBeginStoresAttemptAndBuildsURL(t *testing.T) {
	f := newFixture(t)

	var saved domain.LoginAttempt
	f.repo.EXPECT().SaveAttempt(mock.Anything, mock.Anything).
		Run(func(_ context.Context, a domain.LoginAttempt) { saved = a }).
		Return(nil).Once()
	f.provider.EXPECT().AuthCodeURL(mock.Anything, "secret01", "secret02", "secret03secret04").
		Return("https://accounts.example/auth?state=secret01", nil).Once()

	url, err := f.svc.Begin(context.Background(), "//evil.example")

	require.NoError(t, err)
	require.Equal(t, "https://accounts.example/auth?state=secret01", url)
	require.Equal(t, domain.LoginAttempt{State: "secret01", Nonce: "secret02", Verifier: "secret03secret04", ReturnTo: "/", ExpiresAt: testTime.Add(10 * time.Minute)}, saved)
}

func TestBeginFailures(t *testing.T) {
	t.Run("store", func(t *testing.T) {
		f := newFixture(t)
		f.repo.EXPECT().SaveAttempt(mock.Anything, mock.Anything).Return(errBoom).Once()

		_, err := f.svc.Begin(context.Background(), "/")

		require.ErrorIs(t, err, errBoom)
	})

	t.Run("provider", func(t *testing.T) {
		f := newFixture(t)
		f.repo.EXPECT().SaveAttempt(mock.Anything, mock.Anything).Return(nil).Once()
		f.provider.EXPECT().AuthCodeURL(mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return("", errBoom).Once()

		_, err := f.svc.Begin(context.Background(), "/")

		require.ErrorIs(t, err, errBoom)
	})
}

func attempt() domain.LoginAttempt {
	return domain.LoginAttempt{State: "state", Nonce: "nonce", Verifier: "verifier", ReturnTo: "/decks", ExpiresAt: testTime.Add(time.Minute)}
}

func TestCompleteCreatesSession(t *testing.T) {
	f := newFixture(t)
	userID := uuid.New()
	profile := usecase.Profile{Subject: "sub", Email: "ada@example.com", Name: "Ada"}

	var stored domain.Session
	f.repo.EXPECT().DeleteExpired(mock.Anything, testTime).Return(nil).Once()
	f.repo.EXPECT().TakeAttempt(mock.Anything, "state").Return(attempt(), nil).Once()
	f.provider.EXPECT().Exchange(mock.Anything, "code", "verifier", "nonce").Return(profile, nil).Once()
	f.accounts.EXPECT().SignIn(mock.Anything, "google", profile).Return(userID, nil).Once()
	f.repo.EXPECT().CreateSession(mock.Anything, mock.Anything).
		Run(func(_ context.Context, s domain.Session) { stored = s }).
		Return(nil).Once()

	done, err := f.svc.Complete(context.Background(), "state", "code")

	require.NoError(t, err)
	require.Equal(t, "secret01secret02", done.Token)
	require.Equal(t, userID, done.UserID)
	require.Equal(t, "/decks", done.ReturnTo)
	require.Equal(t, testTime.Add(settings.SessionTTL), done.ExpiresAt)
	require.Equal(t, domain.Session{
		TokenHash:  domain.HashToken("secret01secret02"),
		UserID:     userID,
		CreatedAt:  testTime,
		ExpiresAt:  testTime.Add(settings.SessionTTL),
		LastSeenAt: testTime,
	}, stored)
}

func TestCompleteRejectsUnknownOrExpiredState(t *testing.T) {
	t.Run("unknown", func(t *testing.T) {
		f := newFixture(t)
		f.repo.EXPECT().DeleteExpired(mock.Anything, mock.Anything).Return(nil).Once()
		f.repo.EXPECT().TakeAttempt(mock.Anything, "state").Return(domain.LoginAttempt{}, domain.ErrNotFound).Once()

		_, err := f.svc.Complete(context.Background(), "state", "code")

		require.ErrorIs(t, err, domain.ErrLoginExpired)
	})

	t.Run("expired", func(t *testing.T) {
		f := newFixture(t)
		old := attempt()
		old.ExpiresAt = testTime
		f.repo.EXPECT().DeleteExpired(mock.Anything, mock.Anything).Return(nil).Once()
		f.repo.EXPECT().TakeAttempt(mock.Anything, "state").Return(old, nil).Once()

		_, err := f.svc.Complete(context.Background(), "state", "code")

		require.ErrorIs(t, err, domain.ErrLoginExpired)
		f.provider.AssertNotCalled(t, "Exchange", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	})
}

func TestCompleteProviderRejection(t *testing.T) {
	f := newFixture(t)
	f.repo.EXPECT().DeleteExpired(mock.Anything, mock.Anything).Return(errBoom).Once()
	f.repo.EXPECT().TakeAttempt(mock.Anything, "state").Return(attempt(), nil).Once()
	f.provider.EXPECT().Exchange(mock.Anything, "code", "verifier", "nonce").Return(usecase.Profile{}, errBoom).Once()

	_, err := f.svc.Complete(context.Background(), "state", "code")

	require.ErrorIs(t, err, domain.ErrLoginRejected)
	require.ErrorIs(t, err, errBoom)
	f.accounts.AssertNotCalled(t, "SignIn", mock.Anything, mock.Anything, mock.Anything)
}

func TestCompleteSignInFailureCreatesNoSession(t *testing.T) {
	f := newFixture(t)
	f.repo.EXPECT().DeleteExpired(mock.Anything, mock.Anything).Return(nil).Once()
	f.repo.EXPECT().TakeAttempt(mock.Anything, "state").Return(attempt(), nil).Once()
	f.provider.EXPECT().Exchange(mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(usecase.Profile{Subject: "s"}, nil).Once()
	f.accounts.EXPECT().SignIn(mock.Anything, "google", mock.Anything).Return(uuid.UUID{}, errBoom).Once()

	_, err := f.svc.Complete(context.Background(), "state", "code")

	require.ErrorIs(t, err, errBoom)
	f.repo.AssertNotCalled(t, "CreateSession", mock.Anything, mock.Anything)
}

func session(lastSeen, expires time.Time) domain.Session {
	return domain.Session{TokenHash: domain.HashToken("token"), UserID: uuid.New(), CreatedAt: lastSeen, LastSeenAt: lastSeen, ExpiresAt: expires}
}

func TestAuthenticate(t *testing.T) {
	ctx := context.Background()

	t.Run("fresh session is not renewed", func(t *testing.T) {
		f := newFixture(t)
		s := session(testTime.Add(-time.Minute), testTime.Add(time.Hour))
		f.repo.EXPECT().FindSession(mock.Anything, domain.HashToken("token")).Return(s, nil).Once()

		userID, expires, err := f.svc.Authenticate(ctx, "token")

		require.NoError(t, err)
		require.Equal(t, s.UserID, userID)
		require.Equal(t, s.ExpiresAt, expires)
	})

	t.Run("old session slides forward", func(t *testing.T) {
		f := newFixture(t)
		s := session(testTime.Add(-2*time.Hour), testTime.Add(time.Hour))
		f.repo.EXPECT().FindSession(mock.Anything, mock.Anything).Return(s, nil).Once()
		f.repo.EXPECT().TouchSession(mock.Anything, domain.HashToken("token"), testTime, testTime.Add(settings.SessionTTL)).Return(nil).Once()

		_, expires, err := f.svc.Authenticate(ctx, "token")

		require.NoError(t, err)
		require.Equal(t, testTime.Add(settings.SessionTTL), expires)
	})

	t.Run("expired", func(t *testing.T) {
		f := newFixture(t)
		f.repo.EXPECT().FindSession(mock.Anything, mock.Anything).Return(session(testTime.Add(-time.Hour), testTime), nil).Once()

		_, _, err := f.svc.Authenticate(ctx, "token")

		require.ErrorIs(t, err, domain.ErrUnauthenticated)
	})

	t.Run("unknown", func(t *testing.T) {
		f := newFixture(t)
		f.repo.EXPECT().FindSession(mock.Anything, mock.Anything).Return(domain.Session{}, domain.ErrNotFound).Once()

		_, _, err := f.svc.Authenticate(ctx, "token")

		require.ErrorIs(t, err, domain.ErrUnauthenticated)
	})

	t.Run("empty token", func(t *testing.T) {
		f := newFixture(t)

		_, _, err := f.svc.Authenticate(ctx, "")

		require.ErrorIs(t, err, domain.ErrUnauthenticated)
	})

	t.Run("storage failure is not a rejection", func(t *testing.T) {
		f := newFixture(t)
		f.repo.EXPECT().FindSession(mock.Anything, mock.Anything).Return(domain.Session{}, errBoom).Once()

		_, _, err := f.svc.Authenticate(ctx, "token")

		require.ErrorIs(t, err, errBoom)
		require.NotErrorIs(t, err, domain.ErrUnauthenticated)
	})
}

func TestLogoutAndForget(t *testing.T) {
	ctx := context.Background()

	t.Run("logout", func(t *testing.T) {
		f := newFixture(t)
		f.repo.EXPECT().DeleteSession(mock.Anything, domain.HashToken("token")).Return(nil).Once()

		require.NoError(t, f.svc.Logout(ctx, "token"))
	})

	t.Run("logout of unknown session is fine", func(t *testing.T) {
		f := newFixture(t)
		f.repo.EXPECT().DeleteSession(mock.Anything, mock.Anything).Return(domain.ErrNotFound).Once()

		require.NoError(t, f.svc.Logout(ctx, "token"))
	})

	t.Run("logout without token", func(t *testing.T) {
		require.NoError(t, newFixture(t).svc.Logout(ctx, ""))
	})

	t.Run("forget", func(t *testing.T) {
		f := newFixture(t)
		id := uuid.New()
		f.repo.EXPECT().DeleteUserSessions(mock.Anything, id).Return(errBoom).Once()

		require.ErrorIs(t, f.svc.Forget(ctx, id), errBoom)
	})
}
