package usecase

import (
	"context"
	"errors"
	"log/slog"
	"time"
	"uuid"

	"github.com/aretedu/mneme/internal/assistant/concierge/domain"
)

func (s *Service) duplicateOf(ctx context.Context, kind domain.ReportKind, w Writeup, now time.Time) *uuid.UUID {
	if kind == domain.ReportFailedTask || s.classifier == nil {
		return nil
	}

	open, err := s.repo.OpenReports(ctx, kind, now.Add(-duplicateWindow), 40)
	if err != nil || len(open) == 0 {
		return nil
	}

	m, err := s.classifier.Duplicate(ctx, DuplicateInput{Title: w.Title, Summary: w.Summary, Candidates: open})
	if err != nil {
		if !errors.Is(err, domain.ErrBusy) {
			slog.WarnContext(ctx, "duplicate check failed", "err", err)
		}

		return nil
	}

	t := s.settings.Thresholds
	if m.Of == nil || m.P < t.DuplicateMin || m.Same < t.SameMin {
		return nil
	}

	return m.Of
}
