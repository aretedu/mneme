package objectstore

import (
	"context"
	"errors"
	"io"

	"github.com/aretedu/mneme/internal/drive/files/domain"
	"github.com/aretedu/mneme/internal/drive/files/usecase"
	"github.com/aretedu/mneme/kit/objectstore"
)

type Files struct {
	store *objectstore.Store
}

var _ usecase.Store = Files{}

func NewFiles(store *objectstore.Store) Files {
	return Files{store: store}
}

func (f Files) Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) error {
	return f.store.Put(ctx, key, r, size, contentType)
}

func (f Files) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	body, _, err := f.store.Get(ctx, key)
	if errors.Is(err, objectstore.ErrNotFound) {
		return nil, domain.ErrNotFound
	}

	return body, err
}

func (f Files) Copy(ctx context.Context, src, dst string) error {
	err := f.store.Copy(ctx, src, dst)
	if errors.Is(err, objectstore.ErrNotFound) {
		return domain.ErrNotFound
	}

	return err
}

func (f Files) Delete(ctx context.Context, key string) error {
	return f.store.Delete(ctx, key)
}
