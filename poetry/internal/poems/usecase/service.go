package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"uuid"

	"github.com/aretedu/mneme-poetry/internal/poems/domain"
)

const maxFolders = 500

type Service struct {
	repo     Repository
	stresser Stresser
	now      Clock
	onChange []ChangeHook
	onDelete []DeleteHook
}

func NewService(repo Repository, stresser Stresser, now Clock) *Service {
	return &Service{repo: repo, stresser: stresser, now: now}
}

func (s *Service) OnChange(hook ChangeHook) {
	s.onChange = append(s.onChange, hook)
}

func (s *Service) OnDelete(hook DeleteHook) {
	s.onDelete = append(s.onDelete, hook)
}

func (s *Service) List(ctx context.Context, userID uuid.UUID) ([]domain.Poem, error) {
	return s.repo.List(ctx, userID)
}

func (s *Service) Get(ctx context.Context, userID, id uuid.UUID) (domain.Poem, error) {
	return s.repo.Get(ctx, userID, id)
}

func (s *Service) Create(
	ctx context.Context, userID uuid.UUID, folderID *uuid.UUID, in domain.Input, autoStress bool,
) (domain.Poem, error) {
	count, err := s.repo.Count(ctx, userID)
	if err != nil {
		return domain.Poem{}, err
	}

	if count >= domain.MaxPoems {
		return domain.Poem{}, &domain.ValidationError{Message: "too many poems: at most 2000"}
	}

	if err := s.checkFolder(ctx, userID, folderID); err != nil {
		return domain.Poem{}, err
	}

	poem, err := domain.New(uuid.NewV7(), userID, folderID, in, s.now())
	if err != nil {
		return domain.Poem{}, err
	}

	if autoStress {
		if err := s.stress(ctx, &poem, in); err != nil {
			return domain.Poem{}, err
		}
	}

	if err := s.repo.Insert(ctx, poem); err != nil {
		return domain.Poem{}, err
	}

	slog.InfoContext(ctx, "poem created", "poem_id", poem.ID.String(), "lines", poem.Lines, "language", poem.Language)

	return poem, nil
}

func (s *Service) Update(
	ctx context.Context, userID, id uuid.UUID, in domain.Input, version *int, autoStress bool,
) (domain.Poem, error) {
	poem, err := s.repo.Get(ctx, userID, id)
	if err != nil {
		return domain.Poem{}, err
	}

	if version != nil && *version != poem.Version {
		return domain.Poem{}, domain.ErrConflict
	}

	before := poem.Verse()

	current := poem.Version
	if err := poem.Edit(in, s.now()); err != nil {
		return domain.Poem{}, err
	}

	if autoStress {
		if err := s.stress(ctx, &poem, in); err != nil {
			return domain.Poem{}, err
		}
	}

	if err := s.repo.Update(ctx, poem, current); err != nil {
		return domain.Poem{}, err
	}

	poem.Version = current + 1

	after := poem.Verse()
	for _, hook := range s.onChange {
		if err := hook(ctx, userID, id, before, after); err != nil {
			return domain.Poem{}, fmt.Errorf("poem change hook: %w", err)
		}
	}

	return poem, nil
}

func (s *Service) stress(ctx context.Context, poem *domain.Poem, in domain.Input) error {
	if s.stresser == nil {
		return nil
	}

	text, err := s.stresser.Apply(ctx, poem.Language, poem.Text)
	if err != nil {
		slog.WarnContext(ctx, "automatic stress failed, keeping the text as is", "err", err)
		return nil
	}

	in.Text, in.Title, in.Language = text, poem.Title, poem.Language

	return poem.Edit(in, poem.UpdatedAt)
}

func (s *Service) Move(ctx context.Context, userID, id uuid.UUID, folderID *uuid.UUID) (domain.Poem, error) {
	if err := s.checkFolder(ctx, userID, folderID); err != nil {
		return domain.Poem{}, err
	}

	if err := s.repo.Move(ctx, userID, id, folderID, s.now()); err != nil {
		return domain.Poem{}, err
	}

	return s.repo.Get(ctx, userID, id)
}

func (s *Service) Delete(ctx context.Context, userID, id uuid.UUID) error {
	if _, err := s.repo.Get(ctx, userID, id); err != nil {
		return err
	}

	for _, hook := range s.onDelete {
		if err := hook(ctx, userID, id); err != nil {
			return fmt.Errorf("poem delete hook: %w", err)
		}
	}

	if err := s.repo.Delete(ctx, userID, id); err != nil {
		return err
	}

	slog.InfoContext(ctx, "poem deleted", "poem_id", id.String())

	return nil
}

func (s *Service) DeleteUserData(ctx context.Context, userID uuid.UUID) (int, int, error) {
	poems, err := s.repo.DeleteUserPoems(ctx, userID)
	if err != nil {
		return 0, 0, err
	}

	folders, err := s.repo.DeleteUserFolders(ctx, userID)
	if err != nil {
		return poems, 0, err
	}

	return poems, folders, nil
}

func (s *Service) checkFolder(ctx context.Context, userID uuid.UUID, folderID *uuid.UUID) error {
	if folderID == nil {
		return nil
	}

	folders, err := s.repo.ListFolders(ctx, userID)
	if err != nil {
		return err
	}

	if !slices.ContainsFunc(folders, func(f domain.Folder) bool { return f.ID == *folderID }) {
		return domain.ErrFolderNotFound
	}

	return nil
}

func (s *Service) ListFolders(ctx context.Context, userID uuid.UUID) ([]domain.Folder, error) {
	return s.repo.ListFolders(ctx, userID)
}

func (s *Service) CreateFolder(
	ctx context.Context, userID uuid.UUID, name string, parentID *uuid.UUID,
) (domain.Folder, error) {
	folders, err := s.repo.ListFolders(ctx, userID)
	if err != nil {
		return domain.Folder{}, err
	}

	if len(folders) >= maxFolders {
		return domain.Folder{}, &domain.ValidationError{Message: "too many folders"}
	}

	folder, err := domain.NewFolder(uuid.NewV7(), userID, name, parentID, s.now())
	if err != nil {
		return domain.Folder{}, err
	}

	if err := domain.CheckPlacement(folders, folder.ID, parentID); err != nil {
		return domain.Folder{}, err
	}

	if err := s.repo.InsertFolder(ctx, folder); err != nil {
		return domain.Folder{}, err
	}

	return folder, nil
}

func (s *Service) UpdateFolder(
	ctx context.Context, userID, id uuid.UUID, name string, parentID *uuid.UUID,
) (domain.Folder, error) {
	folders, err := s.repo.ListFolders(ctx, userID)
	if err != nil {
		return domain.Folder{}, err
	}

	i := slices.IndexFunc(folders, func(f domain.Folder) bool { return f.ID == id })
	if i < 0 {
		return domain.Folder{}, domain.ErrFolderNotFound
	}

	folder := folders[i]
	if err := folder.Edit(name, parentID, s.now()); err != nil {
		return domain.Folder{}, err
	}

	if err := domain.CheckPlacement(folders, id, parentID); err != nil {
		return domain.Folder{}, err
	}

	if err := s.repo.UpdateFolder(ctx, folder); err != nil {
		return domain.Folder{}, err
	}

	return folder, nil
}

func (s *Service) DeleteFolder(ctx context.Context, userID, id uuid.UUID) error {
	return s.repo.DeleteFolder(ctx, userID, id)
}
