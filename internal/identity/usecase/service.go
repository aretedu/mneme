package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"uuid"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/aretedu/mneme-kit/telemetry"
	"github.com/aretedu/mneme-users/internal/identity/domain"
)

const instrumentation = "github.com/aretedu/mneme-users/internal/identity"

var (
	tracer        = telemetry.Tracer(instrumentation)
	loginOutcomes = telemetry.Counter(
		instrumentation, "mneme.identity.logins", "{login}", "Completed sign-in attempts by outcome",
	)
	authOutcomes = telemetry.Counter(
		instrumentation, "mneme.identity.authentications", "{request}", "Session checks by outcome",
	)
	sessionsClosed = telemetry.Counter(
		instrumentation, "mneme.identity.logouts", "{session}", "Sessions closed by logout",
	)
)

type Service struct {
	repo     Repository
	provider Provider
	accounts Accounts
	clock    Clock
	secret   Secrets
	settings Settings
}

func NewService(
	repo Repository, provider Provider, accounts Accounts, clock Clock, secret Secrets, settings Settings,
) *Service {
	return &Service{
		repo: repo, provider: provider, accounts: accounts, clock: clock, secret: secret, settings: settings,
	}
}

func (s *Service) now() time.Time {
	return s.clock().UTC().Truncate(time.Microsecond)
}

func (s *Service) Begin(ctx context.Context, returnTo string) (string, error) {
	attempt := domain.LoginAttempt{
		State:     s.secret(),
		Nonce:     s.secret(),
		Verifier:  s.secret() + s.secret(),
		ReturnTo:  domain.SafeReturnTo(returnTo),
		ExpiresAt: s.now().Add(s.settings.LoginTTL),
	}
	if err := s.repo.SaveAttempt(ctx, attempt); err != nil {
		return "", fmt.Errorf("save login attempt: %w", err)
	}

	url, err := s.provider.AuthCodeURL(ctx, attempt.State, attempt.Nonce, attempt.Verifier)
	if err != nil {
		return "", fmt.Errorf("build %s sign-in url: %w", s.provider.Name(), err)
	}

	return url, nil
}

func (s *Service) Complete(ctx context.Context, state, code string) (_ Completed, err error) {
	ctx, span := tracer.Start(ctx, "identity.Complete")

	defer func() {
		outcome := "ok"

		switch {
		case errors.Is(err, domain.ErrLoginExpired):
			outcome = "expired"
		case errors.Is(err, domain.ErrLoginRejected):
			outcome = "rejected"
		case err != nil:
			outcome = "error"
		}

		loginOutcomes.Add(ctx, 1, metric.WithAttributes(
			attribute.String("mneme.provider", s.provider.Name()), attribute.String("mneme.outcome", outcome),
		))
		telemetry.End(span, err)
	}()

	now := s.now()
	if err := s.repo.DeleteExpired(ctx, now); err != nil {
		slog.WarnContext(ctx, "expired sign-in data cleanup failed", "err", err)
	}

	attempt, err := s.repo.TakeAttempt(ctx, state)
	if errors.Is(err, domain.ErrNotFound) {
		return Completed{}, domain.ErrLoginExpired
	}

	if err != nil {
		return Completed{}, fmt.Errorf("take login attempt: %w", err)
	}

	if !attempt.Active(now) {
		return Completed{}, domain.ErrLoginExpired
	}

	profile, err := s.provider.Exchange(ctx, code, attempt.Verifier, attempt.Nonce)
	if err != nil {
		return Completed{}, fmt.Errorf("%w: %w", domain.ErrLoginRejected, err)
	}

	userID, err := s.accounts.SignIn(ctx, s.provider.Name(), profile)
	if err != nil {
		return Completed{}, fmt.Errorf("sign in: %w", err)
	}

	token := s.secret() + s.secret()

	session := domain.Session{
		TokenHash:  domain.HashToken(token),
		UserID:     userID,
		CreatedAt:  now,
		ExpiresAt:  now.Add(s.settings.SessionTTL),
		LastSeenAt: now,
	}
	if err := s.repo.CreateSession(ctx, session); err != nil {
		return Completed{}, fmt.Errorf("create session: %w", err)
	}

	slog.InfoContext(ctx, "signed in", "user_id", userID.String(), "provider", s.provider.Name())

	return Completed{Token: token, UserID: userID, ExpiresAt: session.ExpiresAt, ReturnTo: attempt.ReturnTo}, nil
}

func (s *Service) Authenticate(ctx context.Context, token string) (_ uuid.UUID, _ time.Time, err error) {
	defer func() {
		outcome := "ok"

		switch {
		case errors.Is(err, domain.ErrUnauthenticated):
			outcome = "rejected"
		case err != nil:
			outcome = "error"
		}

		authOutcomes.Add(ctx, 1, metric.WithAttributes(attribute.String("mneme.outcome", outcome)))
	}()

	if token == "" {
		return uuid.UUID{}, time.Time{}, domain.ErrUnauthenticated
	}

	hash := domain.HashToken(token)

	session, err := s.repo.FindSession(ctx, hash)
	if errors.Is(err, domain.ErrNotFound) {
		return uuid.UUID{}, time.Time{}, domain.ErrUnauthenticated
	}

	if err != nil {
		return uuid.UUID{}, time.Time{}, fmt.Errorf("find session: %w", err)
	}

	now := s.now()
	if !session.Active(now) {
		return uuid.UUID{}, time.Time{}, domain.ErrUnauthenticated
	}

	if session.NeedsRenewal(now, s.settings.RenewAfter) {
		session.ExpiresAt = now.Add(s.settings.SessionTTL)
		if err := s.repo.TouchSession(ctx, hash, now, session.ExpiresAt); err != nil {
			return uuid.UUID{}, time.Time{}, fmt.Errorf("renew session: %w", err)
		}
	}

	return session.UserID, session.ExpiresAt, nil
}

func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}

	err := s.repo.DeleteSession(ctx, domain.HashToken(token))
	if errors.Is(err, domain.ErrNotFound) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}

	sessionsClosed.Add(ctx, 1)

	return nil
}

func (s *Service) Forget(ctx context.Context, userID uuid.UUID) error {
	if err := s.repo.DeleteUserSessions(ctx, userID); err != nil {
		return fmt.Errorf("delete sessions of user %s: %w", userID, err)
	}

	return nil
}
