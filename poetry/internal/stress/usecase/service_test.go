package usecase_test

import (
	"compress/gzip"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-poetry/internal/stress/domain"
	"github.com/aretedu/mneme-poetry/internal/stress/usecase"
	"github.com/aretedu/mneme-poetry/internal/stress/usecase/mocks"
)

var now = time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)

const dictionary = "за\u0301мок\nзамо\u0301к\nстари\u0301й\nа все\u0301 ж таки\nкіт\n"

func writeGzip(t *testing.T) string {
	path := filepath.Join(t.TempDir(), "stress.txt.gz")
	f, err := os.Create(path)
	require.NoError(t, err)
	gz := gzip.NewWriter(f)
	_, err = gz.Write([]byte(dictionary))
	require.NoError(t, err)
	require.NoError(t, gz.Close())
	require.NoError(t, f.Close())

	return path
}

func TestLoadImportsEntriesInBatches(t *testing.T) {
	repo := mocks.NewMockRepository(t)
	svc := usecase.NewService(repo, func() time.Time { return now })
	repo.EXPECT().Dictionary(mock.Anything).Return(domain.Dictionary{Digest: "old"}, true, nil)

	var got []domain.Entry
	repo.EXPECT().Replace(mock.Anything, mock.AnythingOfType("string"), now, mock.Anything).RunAndReturn(
		func(_ context.Context, digest string, _ time.Time, next func() ([]domain.Entry, error)) (int, error) {
			require.Len(t, digest, 64)

			for {
				batch, err := next()
				require.NoError(t, err)

				if len(batch) == 0 {
					return len(got), nil
				}

				got = append(got, batch...)
			}
		})
	require.NoError(t, svc.Load(context.Background(), writeGzip(t)))
	require.Equal(t, []domain.Entry{{Word: "замок", Variant: "1"}, {Word: "замок", Variant: "3"}, {Word: "старий", Variant: "4"}}, got)
}

func TestLoadSkipsUpToDateDictionary(t *testing.T) {
	repo := mocks.NewMockRepository(t)
	svc := usecase.NewService(repo, func() time.Time { return now })
	path := writeGzip(t)

	var digest string
	repo.EXPECT().Dictionary(mock.Anything).Return(domain.Dictionary{}, false, nil).Once()
	repo.EXPECT().Replace(mock.Anything, mock.Anything, now, mock.Anything).RunAndReturn(
		func(_ context.Context, d string, _ time.Time, _ func() ([]domain.Entry, error)) (int, error) {
			digest = d
			return 3, nil
		}).Once()
	require.NoError(t, svc.Load(context.Background(), path))
	repo.EXPECT().Dictionary(mock.Anything).Return(domain.Dictionary{Digest: digest, Words: 3}, true, nil).Once()
	require.NoError(t, svc.Load(context.Background(), path))
	require.NoError(t, svc.Load(context.Background(), ""))
}

func TestAnalyzeLooksUpOnlyUkrainian(t *testing.T) {
	repo := mocks.NewMockRepository(t)
	svc := usecase.NewService(repo, func() time.Time { return now })
	got, err := svc.Apply(context.Background(), "en", "record")
	require.NoError(t, err)
	require.Equal(t, "record", got)

	repo.EXPECT().Lookup(mock.Anything, []string{"старий", "замок"}).Return(map[string]string{"старий": "4", "замок": "1;3"}, nil)
	analysis, err := svc.Analyze(context.Background(), "uk", "Старий замок")
	require.NoError(t, err)
	require.Equal(t, "Стари\u0301й замок", analysis.Text)
	require.Len(t, analysis.Findings, 1)
}
