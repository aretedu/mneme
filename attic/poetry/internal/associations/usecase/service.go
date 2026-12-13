package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"uuid"

	"github.com/aretedu/mneme-poetry/internal/associations/domain"
	"github.com/aretedu/mneme-poetry/internal/verse"
)

type Service struct {
	repo  Repository
	poems Poems
	now   Clock
}

func NewService(repo Repository, poems Poems, now Clock) *Service {
	return &Service{repo: repo, poems: poems, now: now}
}

func (s *Service) List(ctx context.Context, userID, poemID uuid.UUID) ([]domain.Association, error) {
	if _, err := s.poems.Lines(ctx, userID, poemID); err != nil {
		return nil, err
	}

	return s.repo.List(ctx, userID, poemID)
}

func (s *Service) Create(
	ctx context.Context, userID, poemID uuid.UUID, start, end int, drawing domain.Drawing,
) (domain.Association, error) {
	lines, err := s.poems.Lines(ctx, userID, poemID)
	if err != nil {
		return domain.Association{}, err
	}

	count, err := s.repo.Count(ctx, userID, poemID)
	if err != nil {
		return domain.Association{}, err
	}

	if count >= domain.MaxPerPoem {
		return domain.Association{}, &domain.ValidationError{
			Message: fmt.Sprintf("a poem can have at most %d associations", domain.MaxPerPoem),
		}
	}

	a, err := domain.New(uuid.NewV7(), userID, poemID, lines, start, end, drawing, s.now())
	if err != nil {
		return domain.Association{}, err
	}

	if err := s.repo.Insert(ctx, a); err != nil {
		return domain.Association{}, err
	}

	return a, nil
}

type Patch struct {
	LineStart *int
	LineEnd   *int
	Drawing   *domain.Drawing
}

func (s *Service) Update(ctx context.Context, userID, id uuid.UUID, patch Patch) (domain.Association, error) {
	a, err := s.repo.Get(ctx, userID, id)
	if err != nil {
		return domain.Association{}, err
	}

	now := s.now()
	if patch.LineStart != nil || patch.LineEnd != nil {
		lines, err := s.poems.Lines(ctx, userID, a.PoemID)
		if err != nil {
			return domain.Association{}, err
		}

		start, end := a.LineStart, a.LineEnd
		if patch.LineStart != nil {
			start = *patch.LineStart
		}

		if patch.LineEnd != nil {
			end = *patch.LineEnd
		}

		if err := a.Place(lines, start, end, now); err != nil {
			return domain.Association{}, err
		}
	}

	if patch.Drawing != nil {
		if err := a.Draw(*patch.Drawing, now); err != nil {
			return domain.Association{}, err
		}
	}

	if err := s.repo.Update(ctx, a); err != nil {
		return domain.Association{}, err
	}

	return a, nil
}

func (s *Service) Delete(ctx context.Context, userID, id uuid.UUID) error {
	return s.repo.Delete(ctx, userID, id)
}

func (s *Service) PoemChanged(ctx context.Context, userID, poemID uuid.UUID, after verse.Poem) error {
	list, err := s.repo.List(ctx, userID, poemID)
	if err != nil {
		return err
	}

	now := s.now()
	moved, detached := 0, 0

	for _, a := range list {
		if !a.Reanchor(after.Lines, now) {
			continue
		}

		if a.Detached {
			detached++
		} else {
			moved++
		}

		if err := s.repo.Update(ctx, a); err != nil {
			return err
		}
	}

	if moved+detached > 0 {
		slog.InfoContext(ctx, "associations re-anchored",
			"poem_id", poemID.String(), "moved", moved, "detached", detached)
	}

	return nil
}

func (s *Service) Attached(ctx context.Context, userID, poemID uuid.UUID) ([]domain.Association, error) {
	list, err := s.repo.List(ctx, userID, poemID)
	if err != nil {
		return nil, err
	}

	out := list[:0]
	for _, a := range list {
		if !a.Detached {
			out = append(out, a)
		}
	}

	return out, nil
}

func (s *Service) PoemDeleted(ctx context.Context, userID, poemID uuid.UUID) error {
	_, err := s.repo.DeletePoem(ctx, userID, poemID)
	return err
}

func (s *Service) DeleteUserData(ctx context.Context, userID uuid.UUID) (int, error) {
	return s.repo.DeleteUser(ctx, userID)
}
