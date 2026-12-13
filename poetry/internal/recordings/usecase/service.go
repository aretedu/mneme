package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"uuid"

	"github.com/aretedu/mneme-poetry/internal/recordings/domain"
)

type Service struct {
	repo  Repository
	poems Poems
	files Files
	now   Clock
}

func NewService(repo Repository, poems Poems, files Files, now Clock) *Service {
	return &Service{repo: repo, poems: poems, files: files, now: now}
}

func (s *Service) List(ctx context.Context, userID, poemID uuid.UUID) ([]domain.Recording, error) {
	if _, err := s.poems.Poem(ctx, userID, poemID); err != nil {
		return nil, err
	}

	return s.repo.List(ctx, userID, poemID)
}

type Upload struct {
	StanzaKey   *string
	ContentType string
	DurationMs  int
	Data        []byte
}

func (s *Service) Create(ctx context.Context, userID, poemID uuid.UUID, up Upload) (domain.Recording, error) {
	poem, err := s.poems.Poem(ctx, userID, poemID)
	if err != nil {
		return domain.Recording{}, err
	}

	media, ext, err := domain.ContentType(up.ContentType, up.Data)
	if err != nil {
		return domain.Recording{}, err
	}

	if err := domain.ValidDuration(up.DurationMs); err != nil {
		return domain.Recording{}, err
	}

	name := poem.Title
	if up.StanzaKey != nil {
		i := slices.Index(poem.StanzaKeys, *up.StanzaKey)
		if i < 0 {
			return domain.Recording{}, &domain.ValidationError{Message: "the stanza is not in the poem"}
		}

		name = fmt.Sprintf("%s · строфа %d", poem.Title, i+1)
	}

	count, err := s.repo.Count(ctx, userID, poemID)
	if err != nil {
		return domain.Recording{}, err
	}

	if count >= domain.MaxPerPoem {
		return domain.Recording{}, &domain.ValidationError{
			Message: fmt.Sprintf("a poem can have at most %d recordings", domain.MaxPerPoem),
		}
	}

	fileID, err := s.files.Store(ctx, userID, safeName(name)+"."+ext, media, up.Data)
	if err != nil {
		return domain.Recording{}, err
	}

	rec := domain.Recording{
		ID:          uuid.NewV7(),
		UserID:      userID,
		PoemID:      poemID,
		StanzaKey:   up.StanzaKey,
		FileID:      fileID,
		ContentType: media,
		Size:        int64(len(up.Data)),
		DurationMs:  up.DurationMs,
		CreatedAt:   s.now(),
	}
	if err := s.repo.Insert(ctx, rec); err != nil {
		if delErr := s.files.Delete(context.WithoutCancel(ctx), userID, []uuid.UUID{fileID}); delErr != nil {
			slog.ErrorContext(ctx, "orphan recording file left in drive", "file_id", fileID.String(), "err", delErr)
		}

		return domain.Recording{}, err
	}

	return rec, nil
}

func (s *Service) Delete(ctx context.Context, userID, id uuid.UUID) error {
	rec, err := s.repo.Get(ctx, userID, id)
	if err != nil {
		return err
	}

	if err := s.repo.Delete(ctx, userID, id); err != nil {
		return err
	}

	if err := s.files.Delete(ctx, userID, []uuid.UUID{rec.FileID}); err != nil {
		slog.WarnContext(ctx, "recording file was not deleted from drive", "file_id", rec.FileID.String(), "err", err)
	}

	return nil
}

func (s *Service) PoemDeleted(ctx context.Context, userID, poemID uuid.UUID) error {
	files, err := s.repo.DeletePoem(ctx, userID, poemID)
	if err != nil {
		return err
	}

	if len(files) == 0 {
		return nil
	}

	if err := s.files.Delete(ctx, userID, files); err != nil {
		slog.WarnContext(ctx, "recording files were not deleted from drive",
			"poem_id", poemID.String(), "files", len(files), "err", err)
	}

	return nil
}

func (s *Service) ReleaseFiles(ctx context.Context, userID uuid.UUID, fileIDs []uuid.UUID) (int, error) {
	return s.repo.DeleteByFiles(ctx, userID, fileIDs)
}

func (s *Service) DeleteUserData(ctx context.Context, userID uuid.UUID) (int, error) {
	return s.repo.DeleteUser(ctx, userID)
}

func safeName(name string) string {
	name = strings.Map(func(r rune) rune {
		if strings.ContainsRune("/\\:*?\"<>|", r) || r < 0x20 {
			return '_'
		}

		return r
	}, name)
	if r := []rune(name); len(r) > 120 {
		name = string(r[:120])
	}

	return name
}
