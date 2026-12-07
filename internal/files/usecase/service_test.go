package usecase_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-drive/internal/files/config"
	"github.com/aretedu/mneme-drive/internal/files/domain"
	"github.com/aretedu/mneme-drive/internal/files/usecase"
	"github.com/aretedu/mneme-drive/internal/files/usecase/mocks"
)

const quota = 1000

var now = time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC)

type deps struct {
	repo   *mocks.MockRepository
	store  *mocks.MockStore
	owners *mocks.MockOwners
}

func newService(t *testing.T) (*usecase.Service, deps) {
	t.Helper()
	d := deps{repo: mocks.NewMockRepository(t), store: mocks.NewMockStore(t), owners: mocks.NewMockOwners(t)}
	cfg := config.Config{DatabaseURL: "x", DefaultQuotaBytes: quota, MaxFileBytes: 500, MaxPageSize: 100}

	return usecase.NewService(cfg, []string{"cards"}, d.repo, d.store, d.owners, nil, func() time.Time { return now }), d
}

func header(owner uuid.UUID, size int64) domain.Header {
	return domain.Header{OwnerID: owner, Service: "cards", Name: "cat", ContentType: "image/png", Size: size}
}

func TestUploadStoresAndReserves(t *testing.T) {
	svc, d := newService(t)
	owner := uuid.NewV7()
	d.repo.EXPECT().Usage(mock.Anything, owner, int64(quota)).Return(domain.Usage{UsedBytes: 10, QuotaBytes: quota}, nil)
	d.store.EXPECT().Put(mock.Anything, mock.MatchedBy(func(k string) bool { return strings.HasPrefix(k, owner.String()+"/") }), mock.Anything, int64(5), "image/png").Run(func(ctx context.Context, key string, r io.Reader, size int64, ct string) {
		got, err := io.ReadAll(r)
		require.NoError(t, err)
		require.Equal(t, "hello", string(got))
	}).Return(nil)
	d.repo.EXPECT().Insert(mock.Anything, mock.MatchedBy(func(f domain.File) bool { return f.OwnerID == owner && f.Size == 5 }), int64(quota)).Return(nil)

	file, err := svc.Upload(context.Background(), header(owner, 5), strings.NewReader("hello"))

	require.NoError(t, err)
	require.Equal(t, "cat", file.Name)
	require.Equal(t, now, file.CreatedAt)
}

func TestUploadRejectsBeforeMovingBytesWhenFull(t *testing.T) {
	svc, d := newService(t)
	owner := uuid.NewV7()
	d.repo.EXPECT().Usage(mock.Anything, owner, int64(quota)).Return(domain.Usage{UsedBytes: 998, QuotaBytes: quota}, nil)

	_, err := svc.Upload(context.Background(), header(owner, 5), strings.NewReader("hello"))

	var quotaErr *domain.QuotaError
	require.ErrorAs(t, err, &quotaErr)
	require.Equal(t, int64(998), quotaErr.Used)
}

func TestUploadDiscardsObjectWhenReservationFails(t *testing.T) {
	svc, d := newService(t)
	owner := uuid.NewV7()
	d.repo.EXPECT().Usage(mock.Anything, owner, int64(quota)).Return(domain.Usage{QuotaBytes: quota}, nil)
	d.store.EXPECT().Put(mock.Anything, mock.Anything, mock.Anything, int64(5), "image/png").Run(func(ctx context.Context, key string, r io.Reader, size int64, ct string) {
		_, _ = io.ReadAll(r)
	}).Return(nil)
	d.repo.EXPECT().Insert(mock.Anything, mock.Anything, int64(quota)).Return(&domain.QuotaError{Used: 999, Quota: quota, Need: 5})
	d.store.EXPECT().Delete(mock.Anything, mock.Anything).Return(nil)

	_, err := svc.Upload(context.Background(), header(owner, 5), strings.NewReader("hello"))

	require.ErrorIs(t, err, domain.ErrQuotaExceeded)
}

func TestUploadRejectsContentOfWrongSize(t *testing.T) {
	for name, content := range map[string]string{"shorter": "hell", "longer": "hello!"} {
		t.Run(name, func(t *testing.T) {
			svc, d := newService(t)
			owner := uuid.NewV7()
			d.repo.EXPECT().Usage(mock.Anything, owner, int64(quota)).Return(domain.Usage{QuotaBytes: quota}, nil)
			d.store.EXPECT().Put(mock.Anything, mock.Anything, mock.Anything, int64(5), "image/png").RunAndReturn(func(ctx context.Context, key string, r io.Reader, size int64, ct string) error {
				buf := make([]byte, size)
				_, err := io.ReadFull(r, buf)

				return err
			})
			d.store.EXPECT().Delete(mock.Anything, mock.Anything).Return(nil)

			_, err := svc.Upload(context.Background(), header(owner, 5), strings.NewReader(content))

			require.ErrorIs(t, err, domain.ErrInvalid)
		})
	}
}

func TestUploadValidatesHeader(t *testing.T) {
	svc, _ := newService(t)

	_, err := svc.Upload(context.Background(), header(uuid.NewV7(), 501), bytes.NewReader(nil))

	require.ErrorIs(t, err, domain.ErrInvalid)
}

func TestCopyCountsAgainstNewOwner(t *testing.T) {
	svc, d := newService(t)
	owner, other := uuid.NewV7(), uuid.NewV7()
	source := domain.File{ID: uuid.NewV7(), OwnerID: owner, Service: "cards", Name: "cat", ContentType: "image/png", Size: 50, ObjectKey: "src"}
	d.repo.EXPECT().Get(mock.Anything, owner, source.ID).Return(source, nil)
	d.repo.EXPECT().Usage(mock.Anything, other, int64(quota)).Return(domain.Usage{QuotaBytes: quota}, nil)
	d.store.EXPECT().Copy(mock.Anything, "src", mock.MatchedBy(func(k string) bool { return strings.HasPrefix(k, other.String()+"/") })).Return(nil)
	d.repo.EXPECT().Insert(mock.Anything, mock.MatchedBy(func(f domain.File) bool { return f.OwnerID == other && f.Name == "copy" }), int64(quota)).Return(nil)

	file, err := svc.Copy(context.Background(), owner, source.ID, other, "copy")

	require.NoError(t, err)
	require.NotEqual(t, source.ID, file.ID)
}

func TestRemoveReleasesInOwnerServiceFirst(t *testing.T) {
	svc, d := newService(t)
	owner := uuid.NewV7()
	file := domain.File{ID: uuid.NewV7(), OwnerID: owner, Service: "cards", Size: 40, ObjectKey: "k"}
	d.repo.EXPECT().Get(mock.Anything, owner, file.ID).Return(file, nil)

	var order []string
	d.owners.EXPECT().Release(mock.Anything, "cards", owner, []uuid.UUID{file.ID}).Run(func(context.Context, string, uuid.UUID, []uuid.UUID) { order = append(order, "release") }).Return(nil)
	d.repo.EXPECT().Delete(mock.Anything, owner, []uuid.UUID{file.ID}, now).Run(func(context.Context, uuid.UUID, []uuid.UUID, time.Time) { order = append(order, "delete") }).Return([]domain.File{file}, nil)
	d.store.EXPECT().Delete(mock.Anything, "k").Return(nil)

	deleted, err := svc.Remove(context.Background(), owner, file.ID)

	require.NoError(t, err)
	require.Equal(t, usecase.Deleted{Files: 1, FreedBytes: 40}, deleted)
	require.Equal(t, []string{"release", "delete"}, order)
}

func TestRemoveKeepsFileWhenOwnerServiceFails(t *testing.T) {
	svc, d := newService(t)
	owner := uuid.NewV7()
	file := domain.File{ID: uuid.NewV7(), OwnerID: owner, Service: "cards", Size: 40, ObjectKey: "k"}
	d.repo.EXPECT().Get(mock.Anything, owner, file.ID).Return(file, nil)
	d.owners.EXPECT().Release(mock.Anything, "cards", owner, []uuid.UUID{file.ID}).Return(errors.New("down"))

	_, err := svc.Remove(context.Background(), owner, file.ID)

	require.ErrorContains(t, err, "down")
}

func TestDeleteToleratesObjectStoreFailures(t *testing.T) {
	svc, d := newService(t)
	owner := uuid.NewV7()
	files := []domain.File{{ID: uuid.NewV7(), Size: 3, ObjectKey: "a"}, {ID: uuid.NewV7(), Size: 4, ObjectKey: "b"}}
	ids := []uuid.UUID{files[0].ID, files[1].ID}
	d.repo.EXPECT().Delete(mock.Anything, owner, ids, now).Return(files, nil)
	d.store.EXPECT().Delete(mock.Anything, "a").Return(errors.New("timeout"))
	d.store.EXPECT().Delete(mock.Anything, "b").Return(nil)

	deleted, err := svc.Delete(context.Background(), owner, ids)

	require.NoError(t, err)
	require.Equal(t, usecase.Deleted{Files: 2, FreedBytes: 7}, deleted)
}

func TestListClampsQuery(t *testing.T) {
	svc, d := newService(t)
	owner := uuid.NewV7()
	d.repo.EXPECT().List(mock.Anything, owner, usecase.ListQuery{Sort: usecase.SortRecent, Limit: 101, Offset: 0}).Return(nil, nil)

	_, err := svc.List(context.Background(), owner, usecase.ListQuery{Sort: "weird", Limit: 5000, Offset: -3})

	require.NoError(t, err)
}

func TestUploadUsesThePlanQuota(t *testing.T) {
	d := deps{repo: mocks.NewMockRepository(t), store: mocks.NewMockStore(t), owners: mocks.NewMockOwners(t)}
	plans := mocks.NewMockPlans(t)
	cfg := config.Config{DatabaseURL: "x", DefaultQuotaBytes: quota, MaxFileBytes: 500, MaxPageSize: 100}
	svc := usecase.NewService(cfg, []string{"cards"}, d.repo, d.store, d.owners, plans, func() time.Time { return now })
	owner := uuid.NewV7()

	const pro = 50 * quota
	plans.EXPECT().QuotaBytes(mock.Anything, owner).Return(int64(pro), nil).Once()
	d.repo.EXPECT().Usage(mock.Anything, owner, int64(pro)).Return(domain.Usage{UsedBytes: quota, QuotaBytes: pro}, nil)
	d.store.EXPECT().Put(mock.Anything, mock.Anything, mock.Anything, int64(5), "image/png").Run(func(_ context.Context, _ string, r io.Reader, _ int64, _ string) {
		_, err := io.ReadAll(r)
		require.NoError(t, err)
	}).Return(nil)
	d.repo.EXPECT().Insert(mock.Anything, mock.Anything, int64(pro)).Return(nil)

	_, err := svc.Upload(context.Background(), header(owner, 5), strings.NewReader("hello"))
	require.NoError(t, err)
}

func TestUsageFallsBackToTheDefaultQuota(t *testing.T) {
	d := deps{repo: mocks.NewMockRepository(t), store: mocks.NewMockStore(t), owners: mocks.NewMockOwners(t)}
	plans := mocks.NewMockPlans(t)
	cfg := config.Config{DatabaseURL: "x", DefaultQuotaBytes: quota, MaxFileBytes: 500, MaxPageSize: 100}
	svc := usecase.NewService(cfg, []string{"cards"}, d.repo, d.store, d.owners, plans, func() time.Time { return now })
	owner := uuid.NewV7()
	plans.EXPECT().QuotaBytes(mock.Anything, owner).Return(0, errors.New("billing is down"))
	d.repo.EXPECT().Usage(mock.Anything, owner, int64(quota)).Return(domain.Usage{QuotaBytes: quota}, nil)

	usage, err := svc.Usage(context.Background(), owner)
	require.NoError(t, err)
	require.EqualValues(t, quota, usage.QuotaBytes)
}
