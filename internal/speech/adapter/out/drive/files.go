package drive

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"
	"uuid"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/aretedu/mneme-audio/internal/speech/domain"
	"github.com/aretedu/mneme-audio/internal/speech/usecase"
	drivev1 "github.com/aretedu/mneme-contracts/gen/go/mneme/drive/v1"
)

const (
	service   = "audio"
	chunkSize = 256 << 10
)

type Files struct {
	client  drivev1.FileServiceClient
	timeout time.Duration
}

var _ usecase.Files = Files{}

func NewFiles(client drivev1.FileServiceClient, timeout time.Duration) Files {
	return Files{client: client, timeout: timeout}
}

func (f Files) Store(ctx context.Context, ownerID uuid.UUID, name, contentType string, data []byte) (uuid.UUID, error) {
	ctx, cancel := context.WithTimeout(ctx, f.timeout)
	defer cancel()
	stream, err := f.client.UploadFile(ctx)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("start upload: %w", mapError(err))
	}
	header := &drivev1.FileHeader{OwnerId: ownerID.String(), Service: service, Name: name, ContentType: contentType, Size: int64(len(data))}
	send := func(req *drivev1.UploadFileRequest) error {
		if err := stream.Send(req); err != nil {
			if errors.Is(err, io.EOF) {
				if _, recvErr := stream.CloseAndRecv(); recvErr != nil {
					return fmt.Errorf("upload: %w", mapError(recvErr))
				}
			}
			return fmt.Errorf("upload: %w", mapError(err))
		}
		return nil
	}
	if err := send(&drivev1.UploadFileRequest{Payload: &drivev1.UploadFileRequest_Header{Header: header}}); err != nil {
		return uuid.UUID{}, err
	}
	for rest := data; len(rest) > 0; {
		n := min(chunkSize, len(rest))
		if err := send(&drivev1.UploadFileRequest{Payload: &drivev1.UploadFileRequest_Chunk{Chunk: rest[:n]}}); err != nil {
			return uuid.UUID{}, err
		}
		rest = rest[n:]
	}
	resp, err := stream.CloseAndRecv()
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("upload: %w", mapError(err))
	}
	id, err := uuid.Parse(resp.GetFile().GetId())
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("drive returned an invalid file id %q", resp.GetFile().GetId())
	}
	return id, nil
}

func (f Files) Delete(ctx context.Context, ownerID uuid.UUID, fileIDs []uuid.UUID) error {
	ids := make([]string, 0, len(fileIDs))
	for _, id := range fileIDs {
		ids = append(ids, id.String())
	}
	ctx, cancel := context.WithTimeout(ctx, f.timeout)
	defer cancel()
	if _, err := f.client.DeleteFiles(ctx, &drivev1.DeleteFilesRequest{OwnerId: ownerID.String(), FileIds: ids}); err != nil {
		return fmt.Errorf("delete: %w", mapError(err))
	}
	return nil
}

func mapError(err error) error {
	switch status.Code(err) {
	case codes.ResourceExhausted:
		return fmt.Errorf("%w: %w", domain.ErrStorageFull, err)
	case codes.InvalidArgument:
		return &domain.ValidationError{Message: status.Convert(err).Message()}
	}
	return err
}
