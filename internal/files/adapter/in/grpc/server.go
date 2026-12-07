package grpc

import (
	"context"
	"errors"
	"io"
	"uuid"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	drivev1 "github.com/aretedu/mneme-contracts/gen/go/mneme/drive/v1"
	"github.com/aretedu/mneme-drive/internal/files/domain"
	"github.com/aretedu/mneme-drive/internal/files/usecase"
)

const chunkSize = 256 << 10

type Server struct {
	drivev1.UnimplementedFileServiceServer

	files usecase.Files
}

func NewServer(files usecase.Files) *Server {
	return &Server{files: files}
}

func (s *Server) UploadFile(
	stream grpc.ClientStreamingServer[drivev1.UploadFileRequest, drivev1.UploadFileResponse],
) error {
	first, err := stream.Recv()
	if err != nil {
		return status.Error(codes.InvalidArgument, "upload must start with a header")
	}

	h := first.GetHeader()
	if h == nil {
		return status.Error(codes.InvalidArgument, "upload must start with a header")
	}

	ownerID, err := parseID("owner id", h.GetOwnerId())
	if err != nil {
		return err
	}

	header := domain.Header{
		OwnerID: ownerID, Service: h.GetService(), Name: h.GetName(),
		ContentType: h.GetContentType(), Size: h.GetSize(),
	}

	file, err := s.files.Upload(stream.Context(), header, &chunks{stream: stream})
	if err != nil {
		return toStatus(err)
	}

	return stream.SendAndClose(&drivev1.UploadFileResponse{File: toProto(file)})
}

func (s *Server) DownloadFile(
	req *drivev1.DownloadFileRequest, stream grpc.ServerStreamingServer[drivev1.DownloadFileResponse],
) error {
	ownerID, err := parseID("owner id", req.GetOwnerId())
	if err != nil {
		return err
	}

	fileID, err := parseID("file id", req.GetFileId())
	if err != nil {
		return err
	}

	file, body, err := s.files.Open(stream.Context(), ownerID, fileID)
	if err != nil {
		return toStatus(err)
	}
	defer body.Close()

	head := &drivev1.DownloadFileResponse{Payload: &drivev1.DownloadFileResponse_File{File: toProto(file)}}
	if err := stream.Send(head); err != nil {
		return err
	}

	buf := make([]byte, chunkSize)
	for {
		n, err := body.Read(buf)
		if n > 0 {
			chunk := &drivev1.DownloadFileResponse{Payload: &drivev1.DownloadFileResponse_Chunk{Chunk: buf[:n]}}
			if sendErr := stream.Send(chunk); sendErr != nil {
				return sendErr
			}
		}

		if errors.Is(err, io.EOF) {
			return nil
		}

		if err != nil {
			return toStatus(err)
		}
	}
}

func (s *Server) CopyFile(ctx context.Context, req *drivev1.CopyFileRequest) (*drivev1.CopyFileResponse, error) {
	ownerID, err := parseID("owner id", req.GetOwnerId())
	if err != nil {
		return nil, err
	}

	fileID, err := parseID("file id", req.GetFileId())
	if err != nil {
		return nil, err
	}

	newOwnerID, err := parseID("new owner id", req.GetNewOwnerId())
	if err != nil {
		return nil, err
	}

	file, err := s.files.Copy(ctx, ownerID, fileID, newOwnerID, req.GetName())
	if err != nil {
		return nil, toStatus(err)
	}

	return &drivev1.CopyFileResponse{File: toProto(file)}, nil
}

func (s *Server) DeleteFiles(
	ctx context.Context, req *drivev1.DeleteFilesRequest,
) (*drivev1.DeleteFilesResponse, error) {
	ownerID, err := parseID("owner id", req.GetOwnerId())
	if err != nil {
		return nil, err
	}

	ids, err := parseIDs(req.GetFileIds())
	if err != nil {
		return nil, err
	}

	deleted, err := s.files.Delete(ctx, ownerID, ids)
	if err != nil {
		return nil, toStatus(err)
	}

	return &drivev1.DeleteFilesResponse{Deleted: deleted.Files, FreedBytes: deleted.FreedBytes}, nil
}

type UserData struct {
	drivev1.UnimplementedUserDataServiceServer

	files usecase.Files
}

func NewUserData(files usecase.Files) *UserData {
	return &UserData{files: files}
}

func (u *UserData) DeleteUserData(
	ctx context.Context, req *drivev1.DeleteUserDataRequest,
) (*drivev1.DeleteUserDataResponse, error) {
	userID, err := parseID("user id", req.GetUserId())
	if err != nil {
		return nil, err
	}

	deleted, err := u.files.DeleteUserData(ctx, userID)
	if err != nil {
		return nil, toStatus(err)
	}

	return &drivev1.DeleteUserDataResponse{Files: deleted.Files, FreedBytes: deleted.FreedBytes}, nil
}

type chunks struct {
	stream grpc.ClientStreamingServer[drivev1.UploadFileRequest, drivev1.UploadFileResponse]
	buf    []byte
}

func (c *chunks) Read(p []byte) (int, error) {
	for len(c.buf) == 0 {
		msg, err := c.stream.Recv()
		if err != nil {
			return 0, err
		}

		if msg.GetHeader() != nil {
			return 0, status.Error(codes.InvalidArgument, "header sent twice")
		}

		c.buf = msg.GetChunk()
	}

	n := copy(p, c.buf)
	c.buf = c.buf[n:]

	return n, nil
}

const maxIDs = 1000

func parseIDs(raw []string) ([]uuid.UUID, error) {
	if len(raw) > maxIDs {
		return nil, status.Errorf(codes.InvalidArgument, "at most %d file ids per call", maxIDs)
	}

	ids := make([]uuid.UUID, 0, len(raw))
	for _, r := range raw {
		id, err := parseID("file id", r)
		if err != nil {
			return nil, err
		}

		ids = append(ids, id)
	}

	return ids, nil
}

func parseID(what, raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil() {
		return uuid.UUID{}, status.Errorf(codes.InvalidArgument, "invalid %s %q", what, raw)
	}

	return id, nil
}

func toStatus(err error) error {
	if _, ok := status.FromError(err); ok && status.Code(err) != codes.Unknown {
		return err
	}

	switch {
	case errors.Is(err, domain.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, domain.ErrQuotaExceeded):
		return status.Error(codes.ResourceExhausted, err.Error())
	case errors.Is(err, domain.ErrInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, err.Error())
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, err.Error())
	default:
		return err
	}
}

func toProto(f domain.File) *drivev1.File {
	return &drivev1.File{
		Id:          f.ID.String(),
		OwnerId:     f.OwnerID.String(),
		Service:     f.Service,
		Name:        f.Name,
		ContentType: f.ContentType,
		Size:        f.Size,
		CreatedAt:   timestamppb.New(f.CreatedAt),
	}
}
