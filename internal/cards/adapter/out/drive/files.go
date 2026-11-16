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

	"github.com/aretedu/mneme-cards/internal/cards/domain"
	"github.com/aretedu/mneme-cards/internal/cards/usecase"
	drivev1 "github.com/aretedu/mneme-contracts/gen/go/mneme/drive/v1"
)

const (
	service   = "cards"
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

func (f Files) Store(ctx context.Context, ownerID uuid.UUID, name string, picture usecase.Picture) (uuid.UUID, error) {
	ctx, cancel := context.WithTimeout(ctx, f.timeout)
	defer cancel()
	stream, err := f.client.UploadFile(ctx)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("start upload: %w", mapError(err))
	}
	header := &drivev1.FileHeader{OwnerId: ownerID.String(), Service: service, Name: name, ContentType: picture.ContentType, Size: int64(len(picture.Data))}
	if err := stream.Send(&drivev1.UploadFileRequest{Payload: &drivev1.UploadFileRequest_Header{Header: header}}); err != nil {
		return uuid.UUID{}, f.closeWith(stream, err)
	}
	for data := picture.Data; len(data) > 0; {
		n := min(chunkSize, len(data))
		if err := stream.Send(&drivev1.UploadFileRequest{Payload: &drivev1.UploadFileRequest_Chunk{Chunk: data[:n]}}); err != nil {
			return uuid.UUID{}, f.closeWith(stream, err)
		}
		data = data[n:]
	}
	resp, err := stream.CloseAndRecv()
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("upload: %w", mapError(err))
	}
	return parseFileID(resp.GetFile())
}

func (f Files) closeWith(stream interface {
	CloseAndRecv() (*drivev1.UploadFileResponse, error)
}, sendErr error) error {
	if errors.Is(sendErr, io.EOF) {
		if _, err := stream.CloseAndRecv(); err != nil {
			return fmt.Errorf("upload: %w", mapError(err))
		}
	}
	return fmt.Errorf("upload: %w", mapError(sendErr))
}

func (f Files) Open(ctx context.Context, ownerID, fileID uuid.UUID) (io.ReadCloser, error) {
	ctx, cancel := context.WithCancel(ctx)
	stream, err := f.client.DownloadFile(ctx, &drivev1.DownloadFileRequest{OwnerId: ownerID.String(), FileId: fileID.String()})
	if err != nil {
		cancel()
		return nil, fmt.Errorf("download: %w", mapError(err))
	}
	first, err := stream.Recv()
	if err != nil {
		cancel()
		return nil, fmt.Errorf("download: %w", mapError(err))
	}
	if first.GetFile() == nil {
		cancel()
		return nil, errors.New("download: drive did not send the file first")
	}
	return &download{recv: stream.Recv, cancel: cancel}, nil
}

func (f Files) Copy(ctx context.Context, ownerID, fileID, newOwnerID uuid.UUID, name string) (uuid.UUID, error) {
	ctx, cancel := context.WithTimeout(ctx, f.timeout)
	defer cancel()
	resp, err := f.client.CopyFile(ctx, &drivev1.CopyFileRequest{OwnerId: ownerID.String(), FileId: fileID.String(), NewOwnerId: newOwnerID.String(), Name: name})
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("copy: %w", mapError(err))
	}
	return parseFileID(resp.GetFile())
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

type download struct {
	recv   func() (*drivev1.DownloadFileResponse, error)
	cancel context.CancelFunc
	buf    []byte
	err    error
}

func (d *download) Read(p []byte) (int, error) {
	for len(d.buf) == 0 {
		if d.err != nil {
			return 0, d.err
		}
		msg, err := d.recv()
		if errors.Is(err, io.EOF) {
			d.err = io.EOF
			continue
		}
		if err != nil {
			d.err = mapError(err)
			continue
		}
		d.buf = msg.GetChunk()
	}
	n := copy(p, d.buf)
	d.buf = d.buf[n:]
	return n, nil
}

func (d *download) Close() error {
	d.cancel()
	return nil
}

func parseFileID(file *drivev1.File) (uuid.UUID, error) {
	id, err := uuid.Parse(file.GetId())
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("drive returned an invalid file id %q", file.GetId())
	}
	return id, nil
}

func mapError(err error) error {
	switch status.Code(err) {
	case codes.NotFound:
		return fmt.Errorf("%w: %w", domain.ErrImageNotFound, err)
	case codes.ResourceExhausted:
		return fmt.Errorf("%w: %w", domain.ErrStorageFull, err)
	case codes.InvalidArgument:
		return &domain.ImageError{Message: status.Convert(err).Message()}
	}
	return err
}
