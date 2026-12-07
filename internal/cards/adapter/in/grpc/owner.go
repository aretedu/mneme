package grpc

import (
	"context"
	"uuid"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	drivev1 "github.com/aretedu/mneme-contracts/gen/go/mneme/drive/v1"
)

const maxFileIDs = 1000

type Releaser interface {
	ReleaseFiles(ctx context.Context, userID uuid.UUID, fileIDs []uuid.UUID) (int, error)
}

type FileOwner struct {
	drivev1.UnimplementedFileOwnerServiceServer

	cards Releaser
}

func NewFileOwner(cards Releaser) *FileOwner {
	return &FileOwner{cards: cards}
}

func (f *FileOwner) ReleaseFiles(
	ctx context.Context, req *drivev1.ReleaseFilesRequest,
) (*drivev1.ReleaseFilesResponse, error) {
	ownerID, err := uuid.Parse(req.GetOwnerId())
	if err != nil || ownerID == uuid.Nil() {
		return nil, status.Errorf(codes.InvalidArgument, "invalid owner id %q", req.GetOwnerId())
	}

	if len(req.GetFileIds()) > maxFileIDs {
		return nil, status.Errorf(codes.InvalidArgument, "at most %d file ids per call", maxFileIDs)
	}

	ids := make([]uuid.UUID, 0, len(req.GetFileIds()))
	for _, raw := range req.GetFileIds() {
		id, err := uuid.Parse(raw)
		if err != nil || id == uuid.Nil() {
			return nil, status.Errorf(codes.InvalidArgument, "invalid file id %q", raw)
		}

		ids = append(ids, id)
	}

	released, err := f.cards.ReleaseFiles(ctx, ownerID, ids)
	if err != nil {
		return nil, err
	}

	return &drivev1.ReleaseFilesResponse{Released: int64(released)}, nil
}
