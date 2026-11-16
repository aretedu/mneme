package drive_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	"github.com/aretedu/mneme-cards/internal/cards/adapter/out/drive"
	"github.com/aretedu/mneme-cards/internal/cards/domain"
	"github.com/aretedu/mneme-cards/internal/cards/usecase"
	drivev1 "github.com/aretedu/mneme-contracts/gen/go/mneme/drive/v1"
)

type fakeDrive struct {
	drivev1.UnimplementedFileServiceServer
	header   *drivev1.FileHeader
	received []byte
	chunks   int
	stored   map[string][]byte
	err      error
	deleted  []string
}

func (f *fakeDrive) UploadFile(stream grpc.ClientStreamingServer[drivev1.UploadFileRequest, drivev1.UploadFileResponse]) error {
	for {
		msg, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		if h := msg.GetHeader(); h != nil {
			f.header = h
			continue
		}
		f.chunks++
		f.received = append(f.received, msg.GetChunk()...)
	}
	if f.err != nil {
		return f.err
	}
	return stream.SendAndClose(&drivev1.UploadFileResponse{File: &drivev1.File{Id: uuid.NewV7().String()}})
}

func (f *fakeDrive) DownloadFile(req *drivev1.DownloadFileRequest, stream grpc.ServerStreamingServer[drivev1.DownloadFileResponse]) error {
	data, ok := f.stored[req.GetFileId()]
	if !ok {
		return status.Error(codes.NotFound, "file not found")
	}
	if err := stream.Send(&drivev1.DownloadFileResponse{Payload: &drivev1.DownloadFileResponse_File{File: &drivev1.File{Id: req.GetFileId()}}}); err != nil {
		return err
	}
	for len(data) > 0 {
		n := min(1000, len(data))
		if err := stream.Send(&drivev1.DownloadFileResponse{Payload: &drivev1.DownloadFileResponse_Chunk{Chunk: data[:n]}}); err != nil {
			return err
		}
		data = data[n:]
	}
	return nil
}

func (f *fakeDrive) CopyFile(context.Context, *drivev1.CopyFileRequest) (*drivev1.CopyFileResponse, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &drivev1.CopyFileResponse{File: &drivev1.File{Id: uuid.NewV7().String()}}, nil
}

func (f *fakeDrive) DeleteFiles(_ context.Context, req *drivev1.DeleteFilesRequest) (*drivev1.DeleteFilesResponse, error) {
	f.deleted = append(f.deleted, req.GetFileIds()...)
	return &drivev1.DeleteFilesResponse{Deleted: int64(len(req.GetFileIds()))}, nil
}

func newFiles(t *testing.T, fake *fakeDrive) drive.Files {
	t.Helper()
	listener := bufconn.Listen(1 << 20)
	srv := grpc.NewServer()
	drivev1.RegisterFileServiceServer(srv, fake)
	go func() { _ = srv.Serve(listener) }()
	t.Cleanup(srv.Stop)
	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	return drive.NewFiles(drivev1.NewFileServiceClient(conn), 5*time.Second)
}

func TestStoreSendsHeaderAndChunks(t *testing.T) {
	fake := &fakeDrive{}
	files := newFiles(t, fake)
	owner := uuid.NewV7()
	data := bytes.Repeat([]byte{7}, 600_000)

	id, err := files.Store(context.Background(), owner, "Кіт", usecase.Picture{Data: data, ContentType: "image/jpeg"})

	require.NoError(t, err)
	require.NotEqual(t, uuid.UUID{}, id)
	require.Equal(t, "cards", fake.header.GetService())
	require.Equal(t, owner.String(), fake.header.GetOwnerId())
	require.Equal(t, int64(len(data)), fake.header.GetSize())
	require.Equal(t, data, fake.received)
	require.Equal(t, 3, fake.chunks)
}

func TestStoreMapsDriveErrors(t *testing.T) {
	for name, tc := range map[string]struct {
		err  error
		want error
	}{
		"quota":   {status.Error(codes.ResourceExhausted, "full"), domain.ErrStorageFull},
		"invalid": {status.Error(codes.InvalidArgument, "bad type"), domain.ErrImageRejected},
	} {
		t.Run(name, func(t *testing.T) {
			files := newFiles(t, &fakeDrive{err: tc.err})

			_, err := files.Store(context.Background(), uuid.NewV7(), "x", usecase.Picture{Data: []byte("abc"), ContentType: "image/png"})

			require.ErrorIs(t, err, tc.want)
		})
	}
}

func TestOpenStreamsContent(t *testing.T) {
	id := uuid.NewV7()
	data := bytes.Repeat([]byte("ab"), 2500)
	files := newFiles(t, &fakeDrive{stored: map[string][]byte{id.String(): data}})

	body, err := files.Open(context.Background(), uuid.NewV7(), id)
	require.NoError(t, err)
	got, err := io.ReadAll(body)
	require.NoError(t, err)
	require.NoError(t, body.Close())

	require.Equal(t, data, got)
}

func TestOpenMissingFile(t *testing.T) {
	files := newFiles(t, &fakeDrive{})

	_, err := files.Open(context.Background(), uuid.NewV7(), uuid.NewV7())

	require.ErrorIs(t, err, domain.ErrImageNotFound)
}

func TestCopyAndDelete(t *testing.T) {
	fake := &fakeDrive{}
	files := newFiles(t, fake)
	ids := []uuid.UUID{uuid.NewV7(), uuid.NewV7()}

	_, err := files.Copy(context.Background(), uuid.NewV7(), ids[0], uuid.NewV7(), "x")
	require.NoError(t, err)
	require.NoError(t, files.Delete(context.Background(), uuid.NewV7(), ids))

	require.Equal(t, []string{ids[0].String(), ids[1].String()}, fake.deleted)

	fake.err = status.Error(codes.ResourceExhausted, "full")
	_, err = files.Copy(context.Background(), uuid.NewV7(), ids[0], uuid.NewV7(), "x")
	require.ErrorIs(t, err, domain.ErrStorageFull)
}
