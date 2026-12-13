package grpc_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	drivev1 "github.com/aretedu/mneme-contracts/gen/go/mneme/drive/v1"
	grpcadapter "github.com/aretedu/mneme-drive/internal/files/adapter/in/grpc"
	"github.com/aretedu/mneme-drive/internal/files/domain"
	"github.com/aretedu/mneme-drive/internal/files/usecase/mocks"
)

func newClient(t *testing.T, files *mocks.MockFiles) drivev1.FileServiceClient {
	t.Helper()
	listener := bufconn.Listen(1 << 20)
	srv := grpc.NewServer()

	drivev1.RegisterFileServiceServer(srv, grpcadapter.NewServer(files))
	go func() { _ = srv.Serve(listener) }()
	t.Cleanup(srv.Stop)
	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	return drivev1.NewFileServiceClient(conn)
}

func TestUploadStreamsChunksIntoUseCase(t *testing.T) {
	files := mocks.NewMockFiles(t)
	client := newClient(t, files)
	owner := uuid.NewV7()
	content := bytes.Repeat([]byte("ab"), 300_000)
	files.EXPECT().Upload(mock.Anything, domain.Header{OwnerID: owner, Service: "cards", Name: "cat", ContentType: "image/png", Size: int64(len(content))}, mock.Anything).
		RunAndReturn(func(_ context.Context, h domain.Header, r io.Reader) (domain.File, error) {
			got, err := io.ReadAll(r)
			if err != nil {
				return domain.File{}, err
			}

			require.Equal(t, content, got)

			return domain.File{ID: uuid.NewV7(), OwnerID: owner, Service: h.Service, Name: h.Name, ContentType: h.ContentType, Size: h.Size, CreatedAt: time.Now()}, nil
		})

	stream, err := client.UploadFile(context.Background())
	require.NoError(t, err)
	require.NoError(t, stream.Send(&drivev1.UploadFileRequest{Payload: &drivev1.UploadFileRequest_Header{Header: &drivev1.FileHeader{OwnerId: owner.String(), Service: "cards", Name: "cat", ContentType: "image/png", Size: int64(len(content))}}}))

	for chunk := range slices.Chunk(content, 100_000) {
		require.NoError(t, stream.Send(&drivev1.UploadFileRequest{Payload: &drivev1.UploadFileRequest_Chunk{Chunk: chunk}}))
	}

	resp, err := stream.CloseAndRecv()

	require.NoError(t, err)
	require.Equal(t, int64(len(content)), resp.GetFile().GetSize())
}

func TestUploadWithoutHeaderIsRejected(t *testing.T) {
	client := newClient(t, mocks.NewMockFiles(t))

	stream, err := client.UploadFile(context.Background())
	require.NoError(t, err)
	require.NoError(t, stream.Send(&drivev1.UploadFileRequest{Payload: &drivev1.UploadFileRequest_Chunk{Chunk: []byte("x")}}))
	_, err = stream.CloseAndRecv()

	require.Equal(t, codes.InvalidArgument, status.Code(err))
}

func TestUploadMapsQuotaToResourceExhausted(t *testing.T) {
	files := mocks.NewMockFiles(t)
	client := newClient(t, files)
	files.EXPECT().Upload(mock.Anything, mock.Anything, mock.Anything).Return(domain.File{}, &domain.QuotaError{Used: 1, Quota: 1, Need: 1})

	stream, err := client.UploadFile(context.Background())
	require.NoError(t, err)
	require.NoError(t, stream.Send(&drivev1.UploadFileRequest{Payload: &drivev1.UploadFileRequest_Header{Header: &drivev1.FileHeader{OwnerId: uuid.NewV7().String(), Service: "cards", ContentType: "image/png", Size: 1}}}))
	_, err = stream.CloseAndRecv()

	require.Equal(t, codes.ResourceExhausted, status.Code(err))
}

func TestDownloadSendsFileThenChunks(t *testing.T) {
	files := mocks.NewMockFiles(t)
	client := newClient(t, files)
	owner, id := uuid.NewV7(), uuid.NewV7()
	content := strings.Repeat("z", 600_000)
	files.EXPECT().Open(mock.Anything, owner, id).Return(domain.File{ID: id, OwnerID: owner, ContentType: "image/png", Size: int64(len(content))}, io.NopCloser(strings.NewReader(content)), nil)

	stream, err := client.DownloadFile(context.Background(), &drivev1.DownloadFileRequest{OwnerId: owner.String(), FileId: id.String()})
	require.NoError(t, err)
	first, err := stream.Recv()
	require.NoError(t, err)
	require.Equal(t, id.String(), first.GetFile().GetId())

	var got bytes.Buffer

	for {
		msg, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}

		require.NoError(t, err)
		got.Write(msg.GetChunk())
	}

	require.Equal(t, content, got.String())
}

func TestDownloadMissingFile(t *testing.T) {
	files := mocks.NewMockFiles(t)
	client := newClient(t, files)
	files.EXPECT().Open(mock.Anything, mock.Anything, mock.Anything).Return(domain.File{}, nil, domain.ErrNotFound)

	stream, err := client.DownloadFile(context.Background(), &drivev1.DownloadFileRequest{OwnerId: uuid.NewV7().String(), FileId: uuid.NewV7().String()})
	require.NoError(t, err)
	_, err = stream.Recv()

	require.Equal(t, codes.NotFound, status.Code(err))
}
