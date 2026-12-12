package usecase

import (
	"context"
	"log/slog"
	"time"
	"uuid"

	"github.com/aretedu/mneme-admin/internal/journal/domain"
)

const (
	maxEntries   = 200
	writeTimeout = 3 * time.Second
)

type Repository interface {
	InsertAction(ctx context.Context, a domain.Action) error
	FinishAction(ctx context.Context, id uuid.UUID, outcome domain.Outcome, failure string, at time.Time) error
	Actions(ctx context.Context, target uuid.UUID, limit int) ([]domain.Action, error)
	InsertView(ctx context.Context, v domain.View) error
	Views(ctx context.Context, target uuid.UUID, limit int) ([]domain.View, error)
	DeleteViewsBefore(ctx context.Context, before time.Time) (int, error)
}

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository, now func() time.Time) *Service {
	return &Service{repo: repo, now: now}
}

func (s *Service) Begin(ctx context.Context, a domain.Action) (domain.Action, error) {
	a.ID, a.At, a.Outcome, a.Error, a.FinishedAt = uuid.NewV7(), s.now().UTC(), domain.Pending, "", nil
	if err := s.repo.InsertAction(ctx, a); err != nil {
		return domain.Action{}, err
	}

	return a, nil
}

func (s *Service) Finish(ctx context.Context, id uuid.UUID, failure error) {
	outcome, text := domain.OK, ""
	if failure != nil {
		outcome, text = domain.Failed, failure.Error()
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), writeTimeout)
	defer cancel()

	if err := s.repo.FinishAction(ctx, id, outcome, text, s.now().UTC()); err != nil {
		slog.ErrorContext(ctx, "admin action outcome not recorded", "action_id", id.String(), "err", err)
	}
}

func (s *Service) Actions(ctx context.Context, target uuid.UUID) ([]domain.Action, error) {
	return s.repo.Actions(ctx, target, maxEntries)
}

func (s *Service) View(ctx context.Context, adminID, target uuid.UUID, section string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), writeTimeout)
	defer cancel()

	if err := s.repo.InsertView(ctx, domain.View{
		ID: uuid.NewV7(), AdminID: adminID, TargetUserID: target, Section: section, At: s.now().UTC(),
	}); err != nil {
		slog.WarnContext(ctx, "admin view not recorded", "target", target.String(), "err", err)
	}
}

func (s *Service) Views(ctx context.Context, target uuid.UUID) ([]domain.View, error) {
	return s.repo.Views(ctx, target, maxEntries)
}

func (s *Service) Janitor(keepViews, every time.Duration) func(context.Context) error {
	return func(ctx context.Context) error {
		ticker := time.NewTicker(every)
		defer ticker.Stop()

		for {
			n, err := s.repo.DeleteViewsBefore(ctx, s.now().Add(-keepViews))
			if err != nil && ctx.Err() == nil {
				slog.WarnContext(ctx, "admin views cleanup failed", "err", err)
			} else if n > 0 {
				slog.InfoContext(ctx, "old admin views deleted", "count", n)
			}

			select {
			case <-ctx.Done():
				return nil
			case <-ticker.C:
			}
		}
	}
}
