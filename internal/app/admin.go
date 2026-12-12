package app

import (
	"context"
	"errors"
	"uuid"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	drivev1 "github.com/aretedu/mneme-contracts/gen/go/mneme/drive/v1"
	"github.com/aretedu/mneme-drive/internal/files/domain"
	"github.com/aretedu/mneme-drive/internal/files/usecase"
)

const maxAdminFiles = 200

type adminServer struct {
	drivev1.UnimplementedAdminServiceServer

	files *usecase.Service
}

func (s adminServer) GetStorage(
	ctx context.Context, req *drivev1.GetStorageRequest,
) (*drivev1.GetStorageResponse, error) {
	userID, err := parseUserID(req.GetUserId())
	if err != nil {
		return nil, err
	}

	storage, err := s.files.Storage(ctx, userID)
	if err != nil {
		return nil, adminError(err)
	}

	resp := &drivev1.GetStorageResponse{
		UsedBytes:  storage.Usage.UsedBytes,
		FileCount:  storage.Usage.Files,
		QuotaBytes: storage.Usage.QuotaBytes,
	}

	if storage.Override != nil {
		resp.HasOverride = true
		resp.OverrideBytes = *storage.Override
	}

	return resp, nil
}

func (s adminServer) ListStoredFiles(
	ctx context.Context, req *drivev1.ListStoredFilesRequest,
) (*drivev1.ListStoredFilesResponse, error) {
	userID, err := parseUserID(req.GetUserId())
	if err != nil {
		return nil, err
	}

	limit := int(req.GetLimit())
	if limit <= 0 || limit > maxAdminFiles {
		limit = maxAdminFiles
	}

	files, err := s.files.List(ctx, userID, usecase.ListQuery{
		Sort: usecase.SortRecent, Limit: limit, Offset: int(req.GetOffset()),
	})
	if err != nil {
		return nil, adminError(err)
	}

	out := make([]*drivev1.StoredFile, 0, len(files))
	for _, file := range files {
		out = append(out, &drivev1.StoredFile{
			Id:          file.ID.String(),
			Service:     file.Service,
			Name:        file.Name,
			ContentType: file.ContentType,
			SizeBytes:   file.Size,
			CreatedAt:   timestamppb.New(file.CreatedAt),
		})
	}

	return &drivev1.ListStoredFilesResponse{Files: out}, nil
}

func (s adminServer) SetQuotaOverride(
	ctx context.Context, req *drivev1.SetQuotaOverrideRequest,
) (*drivev1.SetQuotaOverrideResponse, error) {
	userID, err := parseUserID(req.GetUserId())
	if err != nil {
		return nil, err
	}

	var quota *int64

	if !req.GetClear() {
		value := req.GetQuotaBytes()
		quota = &value
	}

	if err := s.files.SetQuotaOverride(ctx, userID, quota); err != nil {
		return nil, adminError(err)
	}

	return &drivev1.SetQuotaOverrideResponse{}, nil
}

func (s adminServer) DeleteStoredFile(
	ctx context.Context, req *drivev1.DeleteStoredFileRequest,
) (*drivev1.DeleteStoredFileResponse, error) {
	userID, err := parseUserID(req.GetUserId())
	if err != nil {
		return nil, err
	}

	fileID, err := uuid.Parse(req.GetFileId())
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid file id %q", req.GetFileId())
	}

	if _, err := s.files.Remove(ctx, userID, fileID); err != nil {
		return nil, adminError(err)
	}

	return &drivev1.DeleteStoredFileResponse{}, nil
}

func parseUserID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil() {
		return uuid.UUID{}, status.Errorf(codes.InvalidArgument, "invalid user id %q", raw)
	}

	return id, nil
}

func adminError(err error) error {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, domain.ErrInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	}

	return err
}
