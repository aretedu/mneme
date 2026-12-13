package client

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"uuid"

	"github.com/aretedu/mneme/internal/drive/files/domain"
	"github.com/aretedu/mneme/internal/drive/files/usecase"
)

var (
	ErrNotFound = errors.New("file not found in drive")
	ErrQuota    = errors.New("the library is full")
)

type RejectedError struct {
	Message string
}

func (e *RejectedError) Error() string {
	return e.Message
}

type Files interface {
	Upload(ctx context.Context, header domain.Header, content io.Reader) (domain.File, error)
	Open(ctx context.Context, ownerID, fileID uuid.UUID) (domain.File, io.ReadCloser, error)
	Copy(ctx context.Context, ownerID, fileID, newOwnerID uuid.UUID, name string) (domain.File, error)
	Delete(ctx context.Context, ownerID uuid.UUID, fileIDs []uuid.UUID) (usecase.Deleted, error)
}

type Client struct {
	files   Files
	service string
}

func New(files Files, service string) *Client {
	return &Client{files: files, service: service}
}

func (c *Client) Store(
	ctx context.Context, ownerID uuid.UUID, name, contentType string, data []byte,
) (uuid.UUID, error) {
	header := domain.Header{
		OwnerID: ownerID, Service: c.service, Name: name, ContentType: contentType, Size: int64(len(data)),
	}

	file, err := c.files.Upload(ctx, header, bytes.NewReader(data))
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("upload: %w", mapError(err))
	}

	return file.ID, nil
}

func (c *Client) Open(ctx context.Context, ownerID, fileID uuid.UUID) (io.ReadCloser, error) {
	_, body, err := c.files.Open(ctx, ownerID, fileID)
	if err != nil {
		return nil, fmt.Errorf("download: %w", mapError(err))
	}

	return body, nil
}

func (c *Client) Copy(ctx context.Context, ownerID, fileID, newOwnerID uuid.UUID, name string) (uuid.UUID, error) {
	file, err := c.files.Copy(ctx, ownerID, fileID, newOwnerID, name)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("copy: %w", mapError(err))
	}

	return file.ID, nil
}

func (c *Client) Delete(ctx context.Context, ownerID uuid.UUID, fileIDs []uuid.UUID) error {
	if _, err := c.files.Delete(ctx, ownerID, fileIDs); err != nil {
		return fmt.Errorf("delete: %w", mapError(err))
	}

	return nil
}

func mapError(err error) error {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return fmt.Errorf("%w: %w", ErrNotFound, err)
	case errors.Is(err, domain.ErrQuotaExceeded):
		return fmt.Errorf("%w: %w", ErrQuota, err)
	case errors.Is(err, domain.ErrInvalid):
		return &RejectedError{Message: err.Error()}
	default:
		return err
	}
}
