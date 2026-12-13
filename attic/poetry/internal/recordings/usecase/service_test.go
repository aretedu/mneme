package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-poetry/internal/recordings/domain"
	"github.com/aretedu/mneme-poetry/internal/recordings/usecase"
	"github.com/aretedu/mneme-poetry/internal/recordings/usecase/mocks"
)

var (
	owner = uuid.NewV7()
	poem  = uuid.NewV7()
	now   = time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)
	webm  = []byte{0x1a, 0x45, 0xdf, 0xa3, 0, 0}
)

type fixture struct {
	svc   *usecase.Service
	repo  *mocks.MockRepository
	poems *mocks.MockPoems
	files *mocks.MockFiles
}

func newFixture(t *testing.T) fixture {
	f := fixture{repo: mocks.NewMockRepository(t), poems: mocks.NewMockPoems(t), files: mocks.NewMockFiles(t)}
	f.svc = usecase.NewService(f.repo, f.poems, f.files, func() time.Time { return now })

	return f
}

func TestCreateStoresFileWithStanzaName(t *testing.T) {
	f := newFixture(t)
	key := "k2"
	file := uuid.NewV7()
	f.poems.EXPECT().Poem(mock.Anything, owner, poem).Return(usecase.Poem{Title: "Заповіт/1845", StanzaKeys: []string{"k1", "k2"}}, nil)
	f.repo.EXPECT().Count(mock.Anything, owner, poem).Return(0, nil)
	f.files.EXPECT().Store(mock.Anything, owner, "Заповіт_1845 · строфа 2.webm", "audio/webm", webm).Return(file, nil)
	f.repo.EXPECT().Insert(mock.Anything, mock.MatchedBy(func(r domain.Recording) bool { return r.FileID == file && *r.StanzaKey == "k2" && r.Size == 6 })).Return(nil)
	rec, err := f.svc.Create(context.Background(), owner, poem, usecase.Upload{StanzaKey: &key, ContentType: "audio/webm;codecs=opus", DurationMs: 1200, Data: webm})
	require.NoError(t, err)
	require.Equal(t, 1200, rec.DurationMs)
}

func TestCreateRejectsUnknownStanzaAndBadAudio(t *testing.T) {
	f := newFixture(t)
	f.poems.EXPECT().Poem(mock.Anything, owner, poem).Return(usecase.Poem{Title: "x", StanzaKeys: []string{"k1"}}, nil)
	key := "nope"
	_, err := f.svc.Create(context.Background(), owner, poem, usecase.Upload{StanzaKey: &key, ContentType: "audio/webm", Data: webm})
	require.ErrorIs(t, err, domain.ErrInvalid)
	_, err = f.svc.Create(context.Background(), owner, poem, usecase.Upload{ContentType: "audio/webm", Data: []byte("<html>")})
	require.ErrorIs(t, err, domain.ErrInvalid)
}

func TestCreateRemovesFileWhenInsertFails(t *testing.T) {
	f := newFixture(t)
	file := uuid.NewV7()
	f.poems.EXPECT().Poem(mock.Anything, owner, poem).Return(usecase.Poem{Title: "x"}, nil)
	f.repo.EXPECT().Count(mock.Anything, owner, poem).Return(0, nil)
	f.files.EXPECT().Store(mock.Anything, owner, "x.webm", "audio/webm", webm).Return(file, nil)
	f.repo.EXPECT().Insert(mock.Anything, mock.Anything).Return(errors.New("boom"))
	f.files.EXPECT().Delete(mock.Anything, owner, []uuid.UUID{file}).Return(nil)
	_, err := f.svc.Create(context.Background(), owner, poem, usecase.Upload{ContentType: "audio/webm", Data: webm})
	require.Error(t, err)
}

func TestPoemDeletedRemovesFiles(t *testing.T) {
	f := newFixture(t)
	files := []uuid.UUID{uuid.NewV7(), uuid.NewV7()}
	f.repo.EXPECT().DeletePoem(mock.Anything, owner, poem).Return(files, nil)
	f.files.EXPECT().Delete(mock.Anything, owner, files).Return(nil)
	require.NoError(t, f.svc.PoemDeleted(context.Background(), owner, poem))
}

func TestDeleteRemovesRowThenFile(t *testing.T) {
	f := newFixture(t)
	rec := domain.Recording{ID: uuid.NewV7(), UserID: owner, FileID: uuid.NewV7()}
	f.repo.EXPECT().Get(mock.Anything, owner, rec.ID).Return(rec, nil)
	f.repo.EXPECT().Delete(mock.Anything, owner, rec.ID).Return(nil)
	f.files.EXPECT().Delete(mock.Anything, owner, []uuid.UUID{rec.FileID}).Return(errors.New("drive down"))
	require.NoError(t, f.svc.Delete(context.Background(), owner, rec.ID))
}
