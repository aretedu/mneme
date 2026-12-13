package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"uuid"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/aretedu/mneme-audio/internal/lessons"
	lessonsdomain "github.com/aretedu/mneme-audio/internal/lessons/domain"
	lessonsusecase "github.com/aretedu/mneme-audio/internal/lessons/usecase"
	"github.com/aretedu/mneme-audio/internal/speech"
	speechdomain "github.com/aretedu/mneme-audio/internal/speech/domain"
	speechusecase "github.com/aretedu/mneme-audio/internal/speech/usecase"
	audiov1 "github.com/aretedu/mneme-contracts/gen/go/mneme/audio/v1"
	drivev1 "github.com/aretedu/mneme-contracts/gen/go/mneme/drive/v1"
)

type lessonSpeech struct {
	speech *speech.Module
}

var _ lessonsusecase.Speech = lessonSpeech{}

func (l lessonSpeech) Render(ctx context.Context, ownerID uuid.UUID, text, voice string) (lessonsusecase.Audio, error) {
	ref, err := speechdomain.ParseVoiceRef(voice)
	if err != nil {
		return lessonsusecase.Audio{}, mapSpeechError(err)
	}

	audio, err := l.speech.Render(ctx, ownerID, speechusecase.SpeechRequest{Text: text, Voice: ref})
	if err != nil {
		return lessonsusecase.Audio{}, mapSpeechError(err)
	}

	return lessonsusecase.Audio{Samples: audio.Samples, Rate: audio.Rate}, nil
}

func mapSpeechError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, speechdomain.ErrNothingToSay):
		return fmt.Errorf("%w: %w", lessonsdomain.ErrNothingToSay, err)
	case errors.Is(err, speechdomain.ErrBusy):
		return fmt.Errorf("%w: %w", lessonsdomain.ErrBusy, err)
	case errors.Is(err, speechdomain.ErrStorageFull):
		return fmt.Errorf("%w: %w", lessonsdomain.ErrStorageFull, err)
	case errors.Is(err, speechdomain.ErrNotFound):
		return &lessonsdomain.ValidationError{Message: "a voice character of this lesson no longer exists"}
	case errors.Is(err, speechdomain.ErrInvalid), errors.Is(err, speechdomain.ErrVoiceMissing),
		errors.Is(err, speechdomain.ErrTooLong):
		return &lessonsdomain.ValidationError{Message: err.Error()}
	}

	return err
}

type lessonEncoder struct {
	encoder speechusecase.Encoder
}

func (l lessonEncoder) Stream(ctx context.Context, rate int) (lessonsusecase.Stream, error) {
	return l.encoder.Stream(ctx, rate)
}

type fileOwner struct {
	drivev1.UnimplementedFileOwnerServiceServer

	lessons *lessons.Module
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

	jobs, err := f.lessons.ReleaseFiles(ctx, owner, ids)
	if err != nil {
		return nil, err
	}

	return &drivev1.ReleaseFilesResponse{Released: int64(jobs)}, nil
}

type userData struct {
	audiov1.UnimplementedUserDataServiceServer

	speech  *speech.Module
	lessons *lessons.Module
}

func (u userData) DeleteUserData(
	ctx context.Context, req *audiov1.DeleteUserDataRequest,
) (*audiov1.DeleteUserDataResponse, error) {
	owner, err := parseID(req.GetUserId())
	if err != nil {
		return nil, err
	}

	jobs, err := u.lessons.DeleteUserData(ctx, owner)
	if err != nil {
		return nil, err
	}

	characters, err := u.speech.DeleteUserData(ctx, owner)
	if err != nil {
		return nil, err
	}

	slog.InfoContext(ctx, "user audio data deleted", "user_id", owner.String(), "characters", characters, "jobs", jobs)

	return &audiov1.DeleteUserDataResponse{Characters: int64(characters), Jobs: int64(jobs)}, nil
}

func parseID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil() {
		return uuid.UUID{}, status.Errorf(codes.InvalidArgument, "invalid id %q", raw)
	}

	return id, nil
}
