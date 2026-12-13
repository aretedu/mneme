package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"uuid"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/aretedu/mneme-kit/audit"
	"github.com/aretedu/mneme-kit/telemetry"
	"github.com/aretedu/mneme-users/internal/accounts/domain"
)

const instrumentation = "github.com/aretedu/mneme-users/internal/accounts"

var (
	tracer       = telemetry.Tracer(instrumentation)
	usersCreated = telemetry.Counter(instrumentation, "mneme.users.created", "{user}", "Users created on first sign-in")
	usersDeleted = telemetry.Counter(
		instrumentation, "mneme.users.deleted", "{user}", "Users who deleted their account",
	)
	signIns = telemetry.Counter(instrumentation, "mneme.users.sign_ins", "{sign_in}", "Successful sign-ins")
)

type Service struct {
	repo        Repository
	clock       Clock
	audit       audit.Recorder
	deleteHooks []DeleteHook
}

var _ Accounts = (*Service)(nil)

func NewService(repo Repository, clock Clock) *Service {
	return &Service{repo: repo, clock: clock, audit: audit.Discard}
}

func (s *Service) UseAudit(recorder audit.Recorder) {
	s.audit = recorder
}

func (s *Service) OnDelete(hook DeleteHook) {
	s.deleteHooks = append(s.deleteHooks, hook)
}

func (s *Service) now() time.Time {
	return s.clock().UTC().Truncate(time.Microsecond)
}

func (s *Service) SignIn(ctx context.Context, profile domain.ExternalProfile) (_ domain.User, err error) {
	ctx, span := tracer.Start(ctx, "accounts.SignIn")
	defer func() { telemetry.End(span, err) }()

	user, created, err := s.signIn(ctx, profile)
	if err != nil {
		return domain.User{}, err
	}

	span.SetAttributes(attribute.Bool("mneme.user_created", created))
	signIns.Add(ctx, 1, metric.WithAttributes(
		attribute.String("mneme.provider", profile.Provider), attribute.Bool("mneme.new_user", created),
	))

	if created {
		usersCreated.Add(ctx, 1)
		slog.InfoContext(ctx, "user created", "user_id", user.ID.String(), "provider", profile.Provider)
	}

	return user, nil
}

func (s *Service) signIn(ctx context.Context, profile domain.ExternalProfile) (domain.User, bool, error) {
	now := s.now()

	user, found, err := s.repo.FindByIdentity(ctx, profile.Provider, profile.Subject)
	if err != nil {
		return domain.User{}, false, fmt.Errorf("find identity: %w", err)
	}

	if found {
		if user.Blocked() {
			s.audit.Record(ctx, user.ID, "sign_in_rejected", audit.Subject{Type: "identity", ID: profile.Provider},
				map[string]any{"reason": "blocked"})

			return domain.User{}, false, domain.ErrBlocked
		}

		if err := s.repo.TouchIdentity(ctx, profile.Provider, profile.Subject, profile.Email, now); err != nil {
			return domain.User{}, false, fmt.Errorf("touch identity: %w", err)
		}

		return user, false, nil
	}

	user, identity, err := domain.NewUser(uuid.NewV7(), profile, now)
	if err != nil {
		return domain.User{}, false, err
	}

	err = s.repo.Create(ctx, user, identity)
	if errors.Is(err, domain.ErrConflict) {
		existing, found, findErr := s.repo.FindByIdentity(ctx, profile.Provider, profile.Subject)
		if findErr != nil {
			return domain.User{}, false, fmt.Errorf("find identity after conflict: %w", findErr)
		}

		if !found {
			return domain.User{}, false, fmt.Errorf("identity vanished after conflict: %w", err)
		}

		return existing, false, nil
	}

	if err != nil {
		return domain.User{}, false, fmt.Errorf("create user: %w", err)
	}

	return user, true, nil
}

func (s *Service) Get(ctx context.Context, id uuid.UUID) (domain.User, error) {
	user, err := s.repo.Get(ctx, id)
	if err != nil {
		return domain.User{}, fmt.Errorf("get user %s: %w", id, err)
	}

	return user, nil
}

func (s *Service) BatchGet(ctx context.Context, ids []uuid.UUID) ([]domain.User, error) {
	if len(ids) > MaxBatch {
		return nil, &domain.ValidationError{Message: fmt.Sprintf("at most %d ids per request", MaxBatch)}
	}

	if len(ids) == 0 {
		return []domain.User{}, nil
	}

	users, err := s.repo.List(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}

	return users, nil
}

func (s *Service) Rename(ctx context.Context, id uuid.UUID, name string) (domain.User, error) {
	user, err := s.repo.Get(ctx, id)
	if err != nil {
		return domain.User{}, fmt.Errorf("get user %s: %w", id, err)
	}

	if err := user.Rename(name, s.now()); err != nil {
		return domain.User{}, err
	}

	if err := s.repo.Update(ctx, user); err != nil {
		return domain.User{}, fmt.Errorf("update user %s: %w", id, err)
	}

	s.audit.Record(ctx, id, "profile_updated", audit.Subject{Type: "user", ID: id.String()},
		map[string]any{"displayName": user.DisplayName})

	return user, nil
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) (err error) {
	ctx, span := tracer.Start(ctx, "accounts.Delete")
	defer func() { telemetry.End(span, err) }()

	if _, err := s.repo.Get(ctx, id); err != nil {
		return fmt.Errorf("get user %s: %w", id, err)
	}

	for _, hook := range s.deleteHooks {
		if err := hook(ctx, id); err != nil {
			return fmt.Errorf("release user %s: %w", id, err)
		}
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete user %s: %w", id, err)
	}

	usersDeleted.Add(ctx, 1)
	slog.InfoContext(ctx, "user deleted", "user_id", id.String())

	return nil
}

func (s *Service) Search(ctx context.Context, query string, limit, offset int) (Page, error) {
	if limit <= 0 || limit > MaxSearchLimit {
		limit = MaxSearchLimit
	}

	offset = max(offset, 0)

	users, total, err := s.repo.Search(ctx, strings.TrimSpace(query), limit, offset)
	if err != nil {
		return Page{}, err
	}

	identities, err := s.identities(ctx, users)
	if err != nil {
		return Page{}, err
	}

	return Page{Users: users, Identities: identities, Total: total}, nil
}

func (s *Service) Profile(ctx context.Context, id uuid.UUID) (domain.User, []domain.Identity, error) {
	user, err := s.Get(ctx, id)
	if err != nil {
		return domain.User{}, nil, err
	}

	identities, err := s.identities(ctx, []domain.User{user})
	if err != nil {
		return domain.User{}, nil, err
	}

	return user, identities[id], nil
}

func (s *Service) identities(ctx context.Context, users []domain.User) (map[uuid.UUID][]domain.Identity, error) {
	out := make(map[uuid.UUID][]domain.Identity, len(users))
	if len(users) == 0 {
		return out, nil
	}

	ids := make([]uuid.UUID, 0, len(users))
	for _, u := range users {
		ids = append(ids, u.ID)
	}

	list, err := s.repo.Identities(ctx, ids)
	if err != nil {
		return nil, err
	}

	for _, identity := range list {
		out[identity.UserID] = append(out[identity.UserID], identity)
	}

	return out, nil
}

func (s *Service) Resolve(ctx context.Context, ref string) (domain.User, error) {
	ref = strings.TrimSpace(ref)
	if id, err := uuid.Parse(ref); err == nil {
		return s.Get(ctx, id)
	}

	ids, err := s.repo.FindIDsByEmail(ctx, ref)
	if err != nil {
		return domain.User{}, err
	}

	switch len(ids) {
	case 0:
		return domain.User{}, fmt.Errorf("user %q: %w", ref, domain.ErrNotFound)
	case 1:
		return s.Get(ctx, ids[0])
	}

	return domain.User{}, &domain.ValidationError{
		Message: fmt.Sprintf("%d users share the email %s; pass an id", len(ids), ref),
	}
}

func (s *Service) SetRole(ctx context.Context, id uuid.UUID, role domain.Role) error {
	if _, err := domain.ParseRole(string(role)); err != nil {
		return err
	}

	if err := s.repo.SetRole(ctx, id, role, s.now()); err != nil {
		return fmt.Errorf("set role of %s: %w", id, err)
	}

	s.audit.Record(ctx, id, "role_changed", audit.Subject{Type: "user", ID: id.String()},
		map[string]any{"role": string(role)})
	slog.InfoContext(ctx, "user role changed", "user_id", id.String(), "role", string(role))

	return nil
}

func (s *Service) Block(ctx context.Context, id uuid.UUID, reason string) error {
	clean, err := domain.CleanBlockReason(reason)
	if err != nil {
		return err
	}

	now := s.now()
	if err := s.repo.SetBlocked(ctx, id, &now, clean, now); err != nil {
		return fmt.Errorf("block %s: %w", id, err)
	}

	s.audit.Record(ctx, id, "blocked", audit.Subject{Type: "user", ID: id.String()}, map[string]any{"reason": clean})
	slog.InfoContext(ctx, "user blocked", "user_id", id.String())

	return nil
}

func (s *Service) Unblock(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.SetBlocked(ctx, id, nil, "", s.now()); err != nil {
		return fmt.Errorf("unblock %s: %w", id, err)
	}

	s.audit.Record(ctx, id, "unblocked", audit.Subject{Type: "user", ID: id.String()}, nil)
	slog.InfoContext(ctx, "user unblocked", "user_id", id.String())

	return nil
}
