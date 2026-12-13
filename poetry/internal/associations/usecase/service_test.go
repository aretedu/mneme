package usecase_test

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-poetry/internal/associations/domain"
	"github.com/aretedu/mneme-poetry/internal/associations/usecase"
	"github.com/aretedu/mneme-poetry/internal/associations/usecase/mocks"
	"github.com/aretedu/mneme-poetry/internal/verse"
)

var (
	owner = uuid.NewV7()
	poem  = uuid.NewV7()
	now   = time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)
)

func drawing() domain.Drawing {
	return domain.Drawing{Width: 200, Height: 100, Strokes: []domain.Stroke{{Color: "#000000", Width: 3, Points: []int{1, 1, 50, 50}}}}
}

func newService(t *testing.T) (*usecase.Service, *mocks.MockRepository, *mocks.MockPoems) {
	repo, poems := mocks.NewMockRepository(t), mocks.NewMockPoems(t)
	return usecase.NewService(repo, poems, func() time.Time { return now }), repo, poems
}

func TestCreateAnchorsToPoemLines(t *testing.T) {
	svc, repo, poems := newService(t)
	poems.EXPECT().Lines(mock.Anything, owner, poem).Return(verse.Parse("раз\nдва").Lines, nil)
	repo.EXPECT().Count(mock.Anything, owner, poem).Return(0, nil)
	repo.EXPECT().Insert(mock.Anything, mock.MatchedBy(func(a domain.Association) bool { return a.Anchor == "два" && a.LineStart == 1 })).Return(nil)
	_, err := svc.Create(context.Background(), owner, poem, 1, 1, drawing())
	require.NoError(t, err)
}

func TestCreateFailsForMissingPoemAndLimit(t *testing.T) {
	svc, repo, poems := newService(t)
	poems.EXPECT().Lines(mock.Anything, owner, poem).Return(nil, domain.ErrPoemNotFound).Once()
	_, err := svc.Create(context.Background(), owner, poem, 0, 0, drawing())
	require.ErrorIs(t, err, domain.ErrPoemNotFound)

	poems.EXPECT().Lines(mock.Anything, owner, poem).Return(verse.Parse("раз").Lines, nil).Once()
	repo.EXPECT().Count(mock.Anything, owner, poem).Return(domain.MaxPerPoem, nil)
	_, err = svc.Create(context.Background(), owner, poem, 0, 0, drawing())
	require.ErrorIs(t, err, domain.ErrInvalid)
}

func TestPoemChangedUpdatesOnlyMovedOrDetached(t *testing.T) {
	svc, repo, _ := newService(t)
	lines := verse.Parse("раз\nдва\nтри").Lines
	stay, err := domain.New(uuid.NewV7(), owner, poem, lines, 0, 0, drawing(), now)
	require.NoError(t, err)
	moving, err := domain.New(uuid.NewV7(), owner, poem, lines, 2, 2, drawing(), now)
	require.NoError(t, err)
	lost, err := domain.New(uuid.NewV7(), owner, poem, lines, 1, 1, drawing(), now)
	require.NoError(t, err)
	repo.EXPECT().List(mock.Anything, owner, poem).Return([]domain.Association{stay, moving, lost}, nil)
	repo.EXPECT().Update(mock.Anything, mock.MatchedBy(func(a domain.Association) bool { return a.ID == moving.ID && a.LineStart == 1 && !a.Detached })).Return(nil)
	repo.EXPECT().Update(mock.Anything, mock.MatchedBy(func(a domain.Association) bool { return a.ID == lost.ID && a.Detached })).Return(nil)
	require.NoError(t, svc.PoemChanged(context.Background(), owner, poem, verse.Parse("раз\nтри")))
}

func TestUpdateMovesAndRedraws(t *testing.T) {
	svc, repo, poems := newService(t)
	lines := verse.Parse("раз\nдва\nтри").Lines
	a, err := domain.New(uuid.NewV7(), owner, poem, lines, 0, 0, drawing(), now.Add(-time.Hour))
	require.NoError(t, err)
	repo.EXPECT().Get(mock.Anything, owner, a.ID).Return(a, nil)
	poems.EXPECT().Lines(mock.Anything, owner, poem).Return(lines, nil)
	repo.EXPECT().Update(mock.Anything, mock.MatchedBy(func(u domain.Association) bool {
		return u.LineStart == 1 && u.LineEnd == 2 && u.Anchor == "два\nтри" && u.UpdatedAt.Equal(now)
	})).Return(nil)
	start, end := 1, 2
	_, err = svc.Update(context.Background(), owner, a.ID, usecase.Patch{LineStart: &start, LineEnd: &end})
	require.NoError(t, err)
}
