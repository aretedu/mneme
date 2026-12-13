package usecase_test

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-poetry/internal/learning/domain"
	"github.com/aretedu/mneme-poetry/internal/learning/usecase"
	"github.com/aretedu/mneme-poetry/internal/learning/usecase/mocks"
)

var (
	owner = uuid.NewV7()
	poem  = uuid.NewV7()
	now   = time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)
)

var stanzas = []domain.Stanza{{Index: 0, Key: "a", Lines: 4}, {Index: 1, Key: "b", Lines: 4, HasImages: true}}

func newService(t *testing.T) (*usecase.Service, *mocks.MockRepository, *mocks.MockPoems) {
	repo, poems := mocks.NewMockRepository(t), mocks.NewMockPoems(t)
	return usecase.NewService(repo, poems, func() time.Time { return now }), repo, poems
}

func TestLessonStartsWithFirstStanza(t *testing.T) {
	svc, repo, poems := newService(t)
	poems.EXPECT().Stanzas(mock.Anything, owner, poem).Return(stanzas, nil)
	repo.EXPECT().ListPoem(mock.Anything, owner, poem).Return(nil, nil)
	lesson, err := svc.Lesson(context.Background(), owner, poem)
	require.NoError(t, err)
	require.Equal(t, "read", lesson.Next.Mode)
	require.Equal(t, 0, lesson.Next.Stanza.Index)
	require.Len(t, lesson.Stanzas, 2)
	require.False(t, lesson.Stanzas[0].Started)
}

func TestAnswerAdvancesAndLogs(t *testing.T) {
	svc, repo, poems := newService(t)
	poems.EXPECT().Stanzas(mock.Anything, owner, poem).Return(stanzas, nil)

	var (
		saved  domain.Progress
		answer usecase.Answer
	)
	repo.EXPECT().Answer(mock.Anything, owner, poem, "a", mock.Anything).RunAndReturn(
		func(_ context.Context, userID, poemID uuid.UUID, key string, apply func(*domain.Progress) (usecase.Answer, error)) (domain.Progress, error) {
			p := domain.NewProgress(userID, poemID, key)

			var err error
			answer, err = apply(&p)
			saved = p

			return p, err
		})
	repo.EXPECT().ListPoem(mock.Anything, owner, poem).RunAndReturn(func(context.Context, uuid.UUID, uuid.UUID) ([]domain.Progress, error) {
		return []domain.Progress{saved}, nil
	})
	lesson, err := svc.Answer(context.Background(), owner, poem, "a", "read", domain.GradeGood)
	require.NoError(t, err)
	require.Equal(t, domain.StageFade1, saved.Stage)
	require.Equal(t, "read", answer.Stage)
	require.Equal(t, now, answer.AnsweredAt)
	require.Equal(t, "fade1", lesson.Next.Mode)
}

func TestAnswerRejectsStaleModeAndUnknownStanza(t *testing.T) {
	svc, repo, poems := newService(t)
	poems.EXPECT().Stanzas(mock.Anything, owner, poem).Return(stanzas, nil)
	repo.EXPECT().Answer(mock.Anything, owner, poem, "a", mock.Anything).RunAndReturn(
		func(_ context.Context, userID, poemID uuid.UUID, key string, apply func(*domain.Progress) (usecase.Answer, error)) (domain.Progress, error) {
			p := domain.NewProgress(userID, poemID, key)
			_, err := apply(&p)

			return p, err
		})
	_, err := svc.Answer(context.Background(), owner, poem, "a", "letters", domain.GradeGood)
	require.ErrorIs(t, err, domain.ErrStale)

	_, err = svc.Answer(context.Background(), owner, poem, "zzz", "read", domain.GradeGood)
	require.ErrorIs(t, err, domain.ErrStale)
}

func TestOverviewCountsDue(t *testing.T) {
	svc, repo, _ := newService(t)
	past, future := now.Add(-time.Hour), now.Add(time.Hour)
	other := uuid.NewV7()
	repo.EXPECT().ListUser(mock.Anything, owner).Return([]domain.Progress{
		{PoemID: poem, StanzaKey: "a", Stage: domain.StageLearned, DueAt: &past},
		{PoemID: poem, StanzaKey: "b", Stage: domain.StageLearned, DueAt: &future},
		{PoemID: poem, StanzaKey: "c", Stage: domain.StageFade1},
		{PoemID: other, StanzaKey: "x", Stage: domain.StageRead},
	}, nil)
	out, err := svc.Overview(context.Background(), owner)
	require.NoError(t, err)
	require.Equal(t, []usecase.PoemOverview{
		{PoemID: poem, Started: 3, Learned: 2, Due: 1, NextDueAt: &past},
		{PoemID: other, Started: 1},
	}, out)
}
