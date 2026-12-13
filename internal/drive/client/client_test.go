package client_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/drive/client"
	"github.com/aretedu/mneme/internal/drive/files/domain"
	"github.com/aretedu/mneme/internal/drive/files/usecase"
)

type fakeFiles struct {
	header   domain.Header
	received []byte
	stored   []byte
	deleted  []uuid.UUID
	err      error
}

func (f *fakeFiles) Upload(_ context.Context, header domain.Header, content io.Reader) (domain.File, error) {
	if f.err != nil {
		return domain.File{}, f.err
	}

	data, err := io.ReadAll(content)
	if err != nil {
		return domain.File{}, err
	}

	f.header, f.received = header, data

	return domain.File{ID: uuid.NewV7()}, nil
}

func (f *fakeFiles) Open(context.Context, uuid.UUID, uuid.UUID) (domain.File, io.ReadCloser, error) {
	if f.err != nil {
		return domain.File{}, nil, f.err
	}

	return domain.File{}, io.NopCloser(bytes.NewReader(f.stored)), nil
}

func (f *fakeFiles) Copy(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, string) (domain.File, error) {
	if f.err != nil {
		return domain.File{}, f.err
	}

	return domain.File{ID: uuid.NewV7()}, nil
}

func (f *fakeFiles) Delete(_ context.Context, _ uuid.UUID, ids []uuid.UUID) (usecase.Deleted, error) {
	if f.err != nil {
		return usecase.Deleted{}, f.err
	}

	f.deleted = ids

	return usecase.Deleted{Files: int64(len(ids))}, nil
}

func TestStoreSendsHeaderAndContent(t *testing.T) {
	fake := &fakeFiles{}
	owner, data := uuid.NewV7(), bytes.Repeat([]byte("x"), 600<<10)

	id, err := client.New(fake, "cards").Store(context.Background(), owner, "photo.png", "image/png", data)

	require.NoError(t, err)
	require.NotEqual(t, uuid.UUID{}, id)
	require.Equal(t, domain.Header{
		OwnerID: owner, Service: "cards", Name: "photo.png", ContentType: "image/png", Size: int64(len(data)),
	}, fake.header)
	require.Equal(t, data, fake.received)
}

func TestStoreMapsDriveErrors(t *testing.T) {
	for name, tc := range map[string]struct {
		err  error
		want error
	}{
		"missing": {fmt.Errorf("%w: gone", domain.ErrNotFound), client.ErrNotFound},
		"quota":   {domain.ErrQuotaExceeded, client.ErrQuota},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := client.New(&fakeFiles{err: tc.err}, "cards").Store(context.Background(), uuid.NewV7(), "x", "image/png", []byte("abc"))
			require.ErrorIs(t, err, tc.want)
		})
	}

	_, err := client.New(&fakeFiles{err: fmt.Errorf("%w: bad type", domain.ErrInvalid)}, "cards").Store(context.Background(), uuid.NewV7(), "x", "image/png", []byte("abc"))
	rejected, ok := errors.AsType[*client.RejectedError](err)
	require.True(t, ok, err)
	require.Equal(t, "invalid file: bad type", rejected.Message)
}

func TestOpenReturnsContent(t *testing.T) {
	data := []byte("hello")

	body, err := client.New(&fakeFiles{stored: data}, "cards").Open(context.Background(), uuid.NewV7(), uuid.NewV7())
	require.NoError(t, err)

	got, err := io.ReadAll(body)
	require.NoError(t, err)
	require.NoError(t, body.Close())
	require.Equal(t, data, got)
}

func TestOpenMissingFile(t *testing.T) {
	_, err := client.New(&fakeFiles{err: domain.ErrNotFound}, "cards").Open(context.Background(), uuid.NewV7(), uuid.NewV7())

	require.ErrorIs(t, err, client.ErrNotFound)
}

func TestCopyAndDelete(t *testing.T) {
	fake := &fakeFiles{}
	files := client.New(fake, "cards")
	ids := []uuid.UUID{uuid.NewV7(), uuid.NewV7()}

	_, err := files.Copy(context.Background(), uuid.NewV7(), uuid.NewV7(), uuid.NewV7(), "copy.png")
	require.NoError(t, err)
	require.NoError(t, files.Delete(context.Background(), uuid.NewV7(), ids))
	require.Equal(t, ids, fake.deleted)

	fake.err = domain.ErrQuotaExceeded
	_, err = files.Copy(context.Background(), uuid.NewV7(), uuid.NewV7(), uuid.NewV7(), "copy.png")
	require.ErrorIs(t, err, client.ErrQuota)
}
