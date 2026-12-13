package mneme

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	console "github.com/aretedu/mneme/internal/admin/console/usecase"
	"github.com/aretedu/mneme/internal/drive"
	"github.com/aretedu/mneme/internal/drive/files/domain"
	"github.com/aretedu/mneme/internal/drive/files/usecase"
)

const maxAdminFiles = 200

type adminDrive struct {
	drive *drive.Group
}

var _ console.Drive = adminDrive{}

func driveError(err error) error {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return fmt.Errorf("%w: %w", console.ErrNotFound, err)
	case errors.Is(err, domain.ErrInvalid):
		return fmt.Errorf("%w: %w", console.ErrInvalid, err)
	}

	return err
}

func (a adminDrive) Storage(ctx context.Context, userID uuid.UUID) (console.Storage, error) {
	storage, err := a.drive.Service().Storage(ctx, userID)
	if err != nil {
		return console.Storage{}, driveError(err)
	}

	out := console.Storage{
		UsedBytes:  storage.Usage.UsedBytes,
		FileCount:  storage.Usage.Files,
		QuotaBytes: storage.Usage.QuotaBytes,
	}

	if storage.Override != nil {
		out.HasOverride = true
		out.OverrideBytes = *storage.Override
	}

	return out, nil
}

func (a adminDrive) Files(ctx context.Context, userID uuid.UUID, limit, offset int) (console.StoredFiles, error) {
	if limit <= 0 || limit > maxAdminFiles {
		limit = maxAdminFiles
	}

	files, err := a.drive.Service().List(ctx, userID, usecase.ListQuery{
		Sort: usecase.SortRecent, Limit: limit, Offset: offset,
	})
	if err != nil {
		return console.StoredFiles{}, driveError(err)
	}

	out := make([]console.StoredFile, 0, len(files))
	for _, file := range files {
		out = append(out, console.StoredFile{
			ID:          file.ID.String(),
			Service:     file.Service,
			Name:        file.Name,
			ContentType: file.ContentType,
			SizeBytes:   file.Size,
			CreatedAt:   console.Time(file.CreatedAt),
		})
	}

	return console.StoredFiles{Files: out}, nil
}

func (a adminDrive) SetQuotaOverride(ctx context.Context, userID uuid.UUID, quota *int64) error {
	return driveError(a.drive.Service().SetQuotaOverride(ctx, userID, quota))
}

func (a adminDrive) DeleteFile(ctx context.Context, userID, fileID uuid.UUID) error {
	if _, err := a.drive.Service().Remove(ctx, userID, fileID); err != nil {
		return driveError(err)
	}

	return nil
}
