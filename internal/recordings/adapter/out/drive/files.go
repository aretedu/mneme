package drive

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/aretedu/mneme-drive/client"
	"github.com/aretedu/mneme-poetry/internal/recordings/domain"
	"github.com/aretedu/mneme-poetry/internal/recordings/usecase"
)

type Files struct {
	client *client.Client
}

var _ usecase.Files = Files{}

func NewFiles(c *client.Client) Files {
	return Files{client: c}
}

func (f Files) Store(ctx context.Context, ownerID uuid.UUID, name, contentType string, data []byte) (uuid.UUID, error) {
	id, err := f.client.Store(ctx, ownerID, name, contentType, data)
	return id, mapError(err)
}

func (f Files) Delete(ctx context.Context, ownerID uuid.UUID, fileIDs []uuid.UUID) error {
	return mapError(f.client.Delete(ctx, ownerID, fileIDs))
}

func mapError(err error) error {
	if rejected, ok := errors.AsType[*client.RejectedError](err); ok {
		return &domain.ValidationError{Message: rejected.Message}
	}

	if errors.Is(err, client.ErrQuota) {
		return fmt.Errorf("%w: %w", domain.ErrStorageFull, err)
	}

	return err
}
