package drive

import (
	"context"
	"errors"
	"fmt"
	"io"
	"uuid"

	"github.com/aretedu/mneme/internal/cards/cards/domain"
	"github.com/aretedu/mneme/internal/cards/cards/usecase"
	"github.com/aretedu/mneme/internal/drive/client"
)

type Files struct {
	client *client.Client
}

var _ usecase.Files = Files{}

func NewFiles(c *client.Client) Files {
	return Files{client: c}
}

func (f Files) Store(ctx context.Context, ownerID uuid.UUID, name string, picture usecase.Picture) (uuid.UUID, error) {
	id, err := f.client.Store(ctx, ownerID, name, picture.ContentType, picture.Data)
	return id, mapError(err)
}

func (f Files) Open(ctx context.Context, ownerID, fileID uuid.UUID) (io.ReadCloser, error) {
	body, err := f.client.Open(ctx, ownerID, fileID)
	return body, mapError(err)
}

func (f Files) Copy(ctx context.Context, ownerID, fileID, newOwnerID uuid.UUID, name string) (uuid.UUID, error) {
	id, err := f.client.Copy(ctx, ownerID, fileID, newOwnerID, name)
	return id, mapError(err)
}

func (f Files) Delete(ctx context.Context, ownerID uuid.UUID, fileIDs []uuid.UUID) error {
	return mapError(f.client.Delete(ctx, ownerID, fileIDs))
}

func mapError(err error) error {
	if rejected, ok := errors.AsType[*client.RejectedError](err); ok {
		return &domain.ImageError{Message: rejected.Message}
	}

	switch {
	case errors.Is(err, client.ErrNotFound):
		return fmt.Errorf("%w: %w", domain.ErrImageNotFound, err)
	case errors.Is(err, client.ErrQuota):
		return fmt.Errorf("%w: %w", domain.ErrStorageFull, err)
	}

	return err
}
