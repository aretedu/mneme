package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"uuid"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	drivev1 "github.com/aretedu/mneme-contracts/gen/go/mneme/drive/v1"
	poetryv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/poetry/v1"
	"github.com/aretedu/mneme-poetry/internal/associations"
	associationsdomain "github.com/aretedu/mneme-poetry/internal/associations/domain"
	"github.com/aretedu/mneme-poetry/internal/learning"
	learningdomain "github.com/aretedu/mneme-poetry/internal/learning/domain"
	"github.com/aretedu/mneme-poetry/internal/poems"
	poemsdomain "github.com/aretedu/mneme-poetry/internal/poems/domain"
	poemsusecase "github.com/aretedu/mneme-poetry/internal/poems/usecase"
	"github.com/aretedu/mneme-poetry/internal/recordings"
	recordingsdomain "github.com/aretedu/mneme-poetry/internal/recordings/domain"
	recordingsusecase "github.com/aretedu/mneme-poetry/internal/recordings/usecase"
	"github.com/aretedu/mneme-poetry/internal/verse"
)

func missing(err, target error) error {
	if errors.Is(err, poemsdomain.ErrNotFound) {
		return fmt.Errorf("%w: %w", target, err)
	}

	return err
}

type associationPoems struct {
	poems *poems.Module
}

func (a associationPoems) Lines(ctx context.Context, userID, poemID uuid.UUID) ([]verse.Line, error) {
	poem, err := a.poems.Get(ctx, userID, poemID)
	if err != nil {
		return nil, missing(err, associationsdomain.ErrPoemNotFound)
	}

	return poem.Verse().Lines, nil
}

type learningPoems struct {
	poems        *poems.Module
	associations *associations.Module
}

func (l learningPoems) Stanzas(ctx context.Context, userID, poemID uuid.UUID) ([]learningdomain.Stanza, error) {
	poem, err := l.poems.Get(ctx, userID, poemID)
	if err != nil {
		return nil, missing(err, learningdomain.ErrNotFound)
	}

	attached, err := l.associations.Attached(ctx, userID, poemID)
	if err != nil {
		return nil, err
	}

	parsed := poem.Verse()

	out := make([]learningdomain.Stanza, 0, len(parsed.Stanzas))
	for _, s := range parsed.Stanzas {
		first, last := s.Lines[0].Index, s.Lines[len(s.Lines)-1].Index
		images := false

		for _, a := range attached {
			if a.LineStart <= last && a.LineEnd >= first {
				images = true
				break
			}
		}

		out = append(out, learningdomain.Stanza{Index: s.Index, Key: s.Key, Lines: len(s.Lines), HasImages: images})
	}

	return out, nil
}

type recordingPoems struct {
	poems *poems.Module
}

func (r recordingPoems) Poem(ctx context.Context, userID, poemID uuid.UUID) (recordingsusecase.Poem, error) {
	poem, err := r.poems.Get(ctx, userID, poemID)
	if err != nil {
		return recordingsusecase.Poem{}, missing(err, recordingsdomain.ErrPoemNotFound)
	}

	parsed := poem.Verse()

	keys := make([]string, 0, len(parsed.Stanzas))
	for _, s := range parsed.Stanzas {
		keys = append(keys, s.Key)
	}

	return recordingsusecase.Poem{Title: poem.Title, StanzaKeys: keys}, nil
}

func poemChanged(l *learning.Module, a *associations.Module) poemsusecase.ChangeHook {
	return func(ctx context.Context, userID, poemID uuid.UUID, _, after verse.Poem) error {
		keys := make([]string, 0, len(after.Stanzas))
		for _, s := range after.Stanzas {
			keys = append(keys, s.Key)
		}

		if err := l.PoemChanged(ctx, userID, poemID, keys); err != nil {
			return err
		}

		return a.PoemChanged(ctx, userID, poemID, after)
	}
}

type fileOwner struct {
	drivev1.UnimplementedFileOwnerServiceServer

	recordings *recordings.Module
}

func (f fileOwner) ReleaseFiles(
	ctx context.Context, req *drivev1.ReleaseFilesRequest,
) (*drivev1.ReleaseFilesResponse, error) {
	owner, err := parseID(req.GetOwnerId())
	if err != nil {
		return nil, err
	}

	if len(req.GetFileIds()) > 1000 {
		return nil, status.Error(codes.InvalidArgument, "at most 1000 file ids per call")
	}

	ids := make([]uuid.UUID, 0, len(req.GetFileIds()))
	for _, raw := range req.GetFileIds() {
		id, err := parseID(raw)
		if err != nil {
			return nil, err
		}

		ids = append(ids, id)
	}

	released, err := f.recordings.ReleaseFiles(ctx, owner, ids)
	if err != nil {
		return nil, err
	}

	return &drivev1.ReleaseFilesResponse{Released: int64(released)}, nil
}

type userData struct {
	poetryv1.UnimplementedUserDataServiceServer

	poems        *poems.Module
	learning     *learning.Module
	associations *associations.Module
	recordings   *recordings.Module
}

func (u userData) DeleteUserData(
	ctx context.Context, req *poetryv1.DeleteUserDataRequest,
) (*poetryv1.DeleteUserDataResponse, error) {
	owner, err := parseID(req.GetUserId())
	if err != nil {
		return nil, err
	}

	recordingsCount, err := u.recordings.DeleteUserData(ctx, owner)
	if err != nil {
		return nil, err
	}

	associationsCount, err := u.associations.DeleteUserData(ctx, owner)
	if err != nil {
		return nil, err
	}

	progress, err := u.learning.DeleteUserData(ctx, owner)
	if err != nil {
		return nil, err
	}

	poemsCount, folders, err := u.poems.DeleteUserData(ctx, owner)
	if err != nil {
		return nil, err
	}

	slog.InfoContext(ctx, "user poetry data deleted", "user_id", owner.String(), "poems", poemsCount,
		"folders", folders, "associations", associationsCount, "recordings", recordingsCount, "progress", progress)

	return &poetryv1.DeleteUserDataResponse{
		Poems:        int64(poemsCount),
		Folders:      int64(folders),
		Associations: int64(associationsCount),
		Recordings:   int64(recordingsCount),
		Progress:     int64(progress),
	}, nil
}

func parseID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil() {
		return uuid.UUID{}, status.Errorf(codes.InvalidArgument, "invalid id %q", raw)
	}

	return id, nil
}
