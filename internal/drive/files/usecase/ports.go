package usecase

import (
	"context"
	"io"
	"time"
	"uuid"

	"github.com/aretedu/mneme/internal/drive/files/domain"
)

type Sort string

const (
	SortRecent Sort = "recent"
	SortSize   Sort = "size"
)

type ListQuery struct {
	Sort   Sort
	Limit  int
	Offset int
}

type Files interface {
	Upload(ctx context.Context, header domain.Header, content io.Reader) (domain.File, error)
	Open(ctx context.Context, ownerID, fileID uuid.UUID) (domain.File, io.ReadCloser, error)
	Copy(ctx context.Context, ownerID, fileID, newOwnerID uuid.UUID, name string) (domain.File, error)
	Delete(ctx context.Context, ownerID uuid.UUID, fileIDs []uuid.UUID) (Deleted, error)
	Remove(ctx context.Context, ownerID, fileID uuid.UUID) (Deleted, error)
	DeleteUserData(ctx context.Context, ownerID uuid.UUID) (Deleted, error)
	List(ctx context.Context, ownerID uuid.UUID, q ListQuery) ([]domain.File, error)
	Usage(ctx context.Context, ownerID uuid.UUID) (domain.Usage, error)
}

type Deleted struct {
	Files      int64
	FreedBytes int64
}

type Repository interface {
	Insert(ctx context.Context, file domain.File, planQuota int64) error
	Get(ctx context.Context, ownerID, fileID uuid.UUID) (domain.File, error)
	List(ctx context.Context, ownerID uuid.UUID, q ListQuery) ([]domain.File, error)
	Usage(ctx context.Context, ownerID uuid.UUID, planQuota int64) (domain.Usage, error)
	Delete(ctx context.Context, ownerID uuid.UUID, fileIDs []uuid.UUID, at time.Time) ([]domain.File, error)
	DeleteOwner(ctx context.Context, ownerID uuid.UUID) ([]domain.File, error)
	QuotaOverride(ctx context.Context, ownerID uuid.UUID) (*int64, error)
	SetQuotaOverride(ctx context.Context, ownerID uuid.UUID, quota *int64, at time.Time) error
}

type Store interface {
	Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) error
	Get(ctx context.Context, key string) (io.ReadCloser, error)
	Copy(ctx context.Context, src, dst string) error
	Delete(ctx context.Context, key string) error
}

type Plans interface {
	QuotaBytes(ctx context.Context, ownerID uuid.UUID) (int64, error)
}

type Owners interface {
	Release(ctx context.Context, service string, ownerID uuid.UUID, fileIDs []uuid.UUID) error
}

type Clock func() time.Time
