package client

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"
	"uuid"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	drivev1 "github.com/aretedu/mneme-contracts/gen/go/mneme/drive/v1"
)

const chunkSize = 256 << 10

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

type Client struct {
	files   drivev1.FileServiceClient
	service string
	timeout time.Duration
}

func New(files drivev1.FileServiceClient, service string, timeout time.Duration) *Client {
	return &Client{files: files, service: service, timeout: timeout}
}

func (c *Client) Store(
	ctx context.Context, ownerID uuid.UUID, name, contentType string, data []byte,
) (uuid.UUID, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	stream, err := c.files.UploadFile(ctx)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("start upload: %w", mapError(err))
	}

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

	header := &drivev1.FileHeader{
		OwnerId: ownerID.String(), Service: c.service, Name: name, ContentType: contentType, Size: int64(len(data)),
	}
	if err := send(&drivev1.UploadFileRequest{Payload: &drivev1.UploadFileRequest_Header{Header: header}}); err != nil {
		return uuid.UUID{}, err
	}

	for rest := data; len(rest) > 0; {
		n := min(chunkSize, len(rest))

		chunk := &drivev1.UploadFileRequest{Payload: &drivev1.UploadFileRequest_Chunk{Chunk: rest[:n]}}
		if err := send(chunk); err != nil {
			return uuid.UUID{}, err
		}

		rest = rest[n:]
	}

	resp, err := stream.CloseAndRecv()
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("upload: %w", mapError(err))
	}

	return parseFileID(resp.GetFile())
}

func (c *Client) Open(ctx context.Context, ownerID, fileID uuid.UUID) (io.ReadCloser, error) {
	ctx, cancel := context.WithCancel(ctx)

	stream, err := c.files.DownloadFile(ctx, &drivev1.DownloadFileRequest{
		OwnerId: ownerID.String(), FileId: fileID.String(),
	})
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

func (c *Client) Copy(ctx context.Context, ownerID, fileID, newOwnerID uuid.UUID, name string) (uuid.UUID, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	resp, err := c.files.CopyFile(ctx, &drivev1.CopyFileRequest{
		OwnerId: ownerID.String(), FileId: fileID.String(), NewOwnerId: newOwnerID.String(), Name: name,
	})
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("copy: %w", mapError(err))
	}

	return parseFileID(resp.GetFile())
}

func (c *Client) Delete(ctx context.Context, ownerID uuid.UUID, fileIDs []uuid.UUID) error {
	ids := make([]string, 0, len(fileIDs))
	for _, id := range fileIDs {
		ids = append(ids, id.String())
	}

	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	request := &drivev1.DeleteFilesRequest{OwnerId: ownerID.String(), FileIds: ids}
	if _, err := c.files.DeleteFiles(ctx, request); err != nil {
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
		return fmt.Errorf("%w: %w", ErrNotFound, err)
	case codes.ResourceExhausted:
		return fmt.Errorf("%w: %w", ErrQuota, err)
	case codes.InvalidArgument:
		return &RejectedError{Message: status.Convert(err).Message()}
	default:
		return err
	}
}
