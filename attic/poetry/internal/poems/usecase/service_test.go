package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-poetry/internal/poems/domain"
	"github.com/aretedu/mneme-poetry/internal/poems/usecase"
	"github.com/aretedu/mneme-poetry/internal/poems/usecase/mocks"
	"github.com/aretedu/mneme-poetry/internal/verse"
)

var (
	owner = uuid.NewV7()
	now   = time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)
)

type fixture struct {
	svc      *usecase.Service
	repo     *mocks.MockRepository
	stresser *mocks.MockStresser
}

func newFixture(t *testing.T) fixture {
	f := fixture{repo: mocks.NewMockRepository(t), stresser: mocks.NewMockStresser(t)}
	f.svc = usecase.NewService(f.repo, f.stresser, func() time.Time { return now })

	return f
}

func existing(t *testing.T, text string) domain.Poem {
	p, err := domain.New(uuid.NewV7(), owner, nil, domain.Input{Title: "Вірш", Text: text}, now.Add(-time.Hour))
	require.NoError(t, err)

	return p
}

func TestCreateAppliesAutomaticStress(t *testing.T) {
	f := newFixture(t)
	f.repo.EXPECT().Count(mock.Anything, owner).Return(3, nil)
	f.stresser.EXPECT().Apply(mock.Anything, "uk", "Старий замок").Return("Стари\u0301й замок", nil)
	f.repo.EXPECT().Insert(mock.Anything, mock.MatchedBy(func(p domain.Poem) bool {
		return p.Text == "Стари\u0301й замок" && p.Title == "Старий замок" && p.Version == 1
	})).Return(nil)

	p, err := f.svc.Create(context.Background(), owner, nil, domain.Input{Text: "Старий  замок"}, true)
	require.NoError(t, err)
	require.Equal(t, "Стари\u0301й замок", p.Text)
	require.Equal(t, "uk", p.Language)
}

func TestCreateKeepsTextWhenStressFails(t *testing.T) {
	f := newFixture(t)
	f.repo.EXPECT().Count(mock.Anything, owner).Return(0, nil)
	f.stresser.EXPECT().Apply(mock.Anything, "uk", "рядок").Return("", errors.New("db down"))
	f.repo.EXPECT().Insert(mock.Anything, mock.Anything).Return(nil)
	p, err := f.svc.Create(context.Background(), owner, nil, domain.Input{Text: "рядок"}, true)
	require.NoError(t, err)
	require.Equal(t, "рядок", p.Text)
}

func TestCreateRejectsLimitAndUnknownFolder(t *testing.T) {
	f := newFixture(t)
	f.repo.EXPECT().Count(mock.Anything, owner).Return(domain.MaxPoems, nil).Once()
	_, err := f.svc.Create(context.Background(), owner, nil, domain.Input{Text: "x"}, false)
	require.ErrorIs(t, err, domain.ErrInvalid)

	folder := uuid.NewV7()
	f.repo.EXPECT().Count(mock.Anything, owner).Return(0, nil).Once()
	f.repo.EXPECT().ListFolders(mock.Anything, owner).Return(nil, nil)
	_, err = f.svc.Create(context.Background(), owner, &folder, domain.Input{Text: "x"}, false)
	require.ErrorIs(t, err, domain.ErrFolderNotFound)
}

func TestUpdateChecksVersionAndRunsChangeHooks(t *testing.T) {
	f := newFixture(t)
	poem := existing(t, "раз\n\nдва")
	f.repo.EXPECT().Get(mock.Anything, owner, poem.ID).Return(poem, nil)

	stale := 7
	_, err := f.svc.Update(context.Background(), owner, poem.ID, domain.Input{Text: "три"}, &stale, false)
	require.ErrorIs(t, err, domain.ErrConflict)

	var before, after verse.Poem
	f.svc.OnChange(func(_ context.Context, userID, poemID uuid.UUID, b, a verse.Poem) error {
		require.Equal(t, owner, userID)
		require.Equal(t, poem.ID, poemID)
		before, after = b, a

		return nil
	})
	f.repo.EXPECT().Update(mock.Anything, mock.MatchedBy(func(p domain.Poem) bool { return p.Text == "раз\n\nтри" }), 1).Return(nil)
	current := 1
	updated, err := f.svc.Update(context.Background(), owner, poem.ID, domain.Input{Title: "Вірш", Text: "раз\n\nтри"}, &current, false)
	require.NoError(t, err)
	require.Equal(t, 2, updated.Version)
	require.Equal(t, "два", before.Stanzas[1].Lines[0].Text)
	require.Equal(t, "три", after.Stanzas[1].Lines[0].Text)
}

func TestDeleteRunsHooksBeforeRemoving(t *testing.T) {
	f := newFixture(t)
	poem := existing(t, "раз")

	var calls []string
	f.svc.OnDelete(func(context.Context, uuid.UUID, uuid.UUID) error { calls = append(calls, "hook"); return nil })
	f.repo.EXPECT().Get(mock.Anything, owner, poem.ID).Return(poem, nil)
	f.repo.EXPECT().Delete(mock.Anything, owner, poem.ID).RunAndReturn(func(context.Context, uuid.UUID, uuid.UUID) error {
		calls = append(calls, "delete")
		return nil
	})
	require.NoError(t, f.svc.Delete(context.Background(), owner, poem.ID))
	require.Equal(t, []string{"hook", "delete"}, calls)
}

func TestDeleteMissingPoemSkipsHooks(t *testing.T) {
	f := newFixture(t)
	id := uuid.NewV7()
	f.svc.OnDelete(func(context.Context, uuid.UUID, uuid.UUID) error { t.Fatal("hook must not run"); return nil })
	f.repo.EXPECT().Get(mock.Anything, owner, id).Return(domain.Poem{}, domain.ErrNotFound)
	require.ErrorIs(t, f.svc.Delete(context.Background(), owner, id), domain.ErrNotFound)
}

func TestFolderPlacement(t *testing.T) {
	f := newFixture(t)
	parent := domain.Folder{ID: uuid.NewV7(), UserID: owner, Name: "Шевченко"}
	f.repo.EXPECT().ListFolders(mock.Anything, owner).Return([]domain.Folder{parent}, nil)
	f.repo.EXPECT().InsertFolder(mock.Anything, mock.MatchedBy(func(fl domain.Folder) bool { return *fl.ParentID == parent.ID })).Return(nil)
	folder, err := f.svc.CreateFolder(context.Background(), owner, " Кобзар ", &parent.ID)
	require.NoError(t, err)
	require.Equal(t, "Кобзар", folder.Name)
}
