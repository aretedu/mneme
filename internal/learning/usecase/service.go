package usecase

import (
	"context"
	"slices"
	"time"
	"uuid"

	"github.com/aretedu/mneme-poetry/internal/learning/domain"
)

type Service struct {
	repo  Repository
	poems Poems
	now   Clock
}

func NewService(repo Repository, poems Poems, now Clock) *Service {
	return &Service{repo: repo, poems: poems, now: now}
}

type StanzaState struct {
	Stanza   domain.Stanza
	Progress domain.Progress
	Started  bool
}

type Lesson struct {
	Stanzas   []StanzaState
	Next      *domain.Step
	NextDueAt *time.Time
}

func (s *Service) Lesson(ctx context.Context, userID, poemID uuid.UUID) (Lesson, error) {
	stanzas, err := s.poems.Stanzas(ctx, userID, poemID)
	if err != nil {
		return Lesson{}, err
	}

	rows, err := s.repo.ListPoem(ctx, userID, poemID)
	if err != nil {
		return Lesson{}, err
	}

	return build(stanzas, rows, s.now()), nil
}

func build(stanzas []domain.Stanza, rows []domain.Progress, now time.Time) Lesson {
	progress := make(map[string]domain.Progress, len(rows))
	for _, p := range rows {
		progress[p.StanzaKey] = p
	}

	out := Lesson{Stanzas: make([]StanzaState, 0, len(stanzas))}
	for _, st := range stanzas {
		p, ok := progress[st.Key]
		if !ok {
			p = domain.NewProgress(uuid.UUID{}, uuid.UUID{}, st.Key)
		}

		p.Normalize(st)
		out.Stanzas = append(out.Stanzas, StanzaState{Stanza: st, Progress: p, Started: ok})
	}

	out.Next, out.NextDueAt = domain.Next(stanzas, progress, now)

	return out
}

func (s *Service) Answer(
	ctx context.Context, userID, poemID uuid.UUID, key, mode string, grade domain.Grade,
) (Lesson, error) {
	stanzas, err := s.poems.Stanzas(ctx, userID, poemID)
	if err != nil {
		return Lesson{}, err
	}

	i := slices.IndexFunc(stanzas, func(st domain.Stanza) bool { return st.Key == key })
	if i < 0 {
		return Lesson{}, domain.ErrStale
	}

	stanza := stanzas[i]
	now := s.now()

	_, err = s.repo.Answer(ctx, userID, poemID, key, func(p *domain.Progress) (Answer, error) {
		p.Normalize(stanza)

		if p.Mode() != mode {
			return Answer{}, domain.ErrStale
		}

		stage := p.Mode()
		if err := p.Answer(grade, stanza, now); err != nil {
			return Answer{}, err
		}

		return Answer{Grade: grade, Stage: stage, AnsweredAt: now}, nil
	})
	if err != nil {
		return Lesson{}, err
	}

	rows, err := s.repo.ListPoem(ctx, userID, poemID)
	if err != nil {
		return Lesson{}, err
	}

	return build(stanzas, rows, now), nil
}

func (s *Service) Reset(ctx context.Context, userID, poemID uuid.UUID) error {
	if _, err := s.poems.Stanzas(ctx, userID, poemID); err != nil {
		return err
	}

	_, err := s.repo.DeletePoem(ctx, userID, poemID)

	return err
}

type PoemOverview struct {
	PoemID    uuid.UUID
	Started   int
	Learned   int
	Due       int
	NextDueAt *time.Time
}

func (s *Service) Overview(ctx context.Context, userID uuid.UUID) ([]PoemOverview, error) {
	rows, err := s.repo.ListUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	now := s.now()
	byPoem := map[uuid.UUID]*PoemOverview{}

	var order []uuid.UUID

	for _, p := range rows {
		o, ok := byPoem[p.PoemID]
		if !ok {
			o = &PoemOverview{PoemID: p.PoemID}
			byPoem[p.PoemID] = o
			order = append(order, p.PoemID)
		}

		o.Started++
		if p.Learned() {
			o.Learned++
			if p.Due(now) {
				o.Due++
			}

			if p.DueAt != nil && (o.NextDueAt == nil || p.DueAt.Before(*o.NextDueAt)) {
				due := *p.DueAt
				o.NextDueAt = &due
			}
		}
	}

	out := make([]PoemOverview, 0, len(order))
	for _, id := range order {
		out = append(out, *byPoem[id])
	}

	return out, nil
}

func (s *Service) PoemChanged(ctx context.Context, userID, poemID uuid.UUID, keys []string) error {
	_, err := s.repo.DeleteStale(ctx, userID, poemID, keys)
	return err
}

func (s *Service) PoemDeleted(ctx context.Context, userID, poemID uuid.UUID) error {
	_, err := s.repo.DeletePoem(ctx, userID, poemID)
	return err
}

func (s *Service) DeleteUserData(ctx context.Context, userID uuid.UUID) (int, error) {
	return s.repo.DeleteUser(ctx, userID)
}
