package storage

import (
	"context"
	"errors"
	"io"

	"github.com/aretedu/mneme-cards/internal/cards/domain"
	"github.com/aretedu/mneme-cards/internal/cards/usecase"
	"github.com/aretedu/mneme-kit/images"
	"github.com/aretedu/mneme-kit/objectstore"
)

type Blobs struct {
	store *objectstore.Store
}

var _ usecase.Blobs = Blobs{}

func NewBlobs(store *objectstore.Store) Blobs {
	return Blobs{store: store}
}

func (b Blobs) Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) error {
	return b.store.Put(ctx, key, r, size, contentType)
}

func (b Blobs) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	body, _, err := b.store.Get(ctx, key)
	if errors.Is(err, objectstore.ErrNotFound) {
		return nil, domain.ErrImageNotFound
	}
	return body, err
}

func (b Blobs) Copy(ctx context.Context, src, dst string) error {
	err := b.store.Copy(ctx, src, dst)
	if errors.Is(err, objectstore.ErrNotFound) {
		return domain.ErrImageNotFound
	}
	return err
}

func (b Blobs) Delete(ctx context.Context, key string) error {
	return b.store.Delete(ctx, key)
}

type Processor struct {
	limits images.Limits
}

var _ usecase.ImageProcessor = Processor{}

func NewProcessor(limits images.Limits) Processor {
	return Processor{limits: limits}
}

func (p Processor) Normalize(r io.Reader) (usecase.Picture, error) {
	img, err := images.Normalize(r, p.limits)
	switch {
	case errors.Is(err, images.ErrTooLarge), errors.Is(err, images.ErrUnsupported), errors.Is(err, images.ErrInvalid):
		return usecase.Picture{}, &domain.ImageError{Message: err.Error()}
	case err != nil:
		return usecase.Picture{}, err
	}
	return usecase.Picture{Data: img.Data, ContentType: img.ContentType, Width: img.Width, Height: img.Height}, nil
}
