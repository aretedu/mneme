package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"
	"uuid"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	"github.com/aretedu/mneme/internal/cards/decks/domain"
	"github.com/aretedu/mneme/kit/audit"
	"github.com/aretedu/mneme/kit/telemetry"
)

const instrumentation = "github.com/aretedu/mneme/internal/cards/decks"

var (
	tracer       = telemetry.Tracer(instrumentation)
	decksCreated = telemetry.Counter(instrumentation, "mneme.decks.created", "{deck}", "Decks created")
	decksDeleted = telemetry.Counter(instrumentation, "mneme.decks.deleted", "{deck}", "Decks deleted")
	decksCopied  = telemetry.Counter(
		instrumentation, "mneme.decks.copied", "{deck}", "Decks copied from the registry or a share link",
	)
	visibility = telemetry.Counter(
		instrumentation, "mneme.decks.visibility_changes", "{change}", "Deck visibility changes by target visibility",
	)
)

const (
	minShareTokenLength = 20
	maxShareTokenLength = 128
)

type Service struct {
	repo        Repository
	clock       Clock
	secret      Secrets
	audit       audit.Recorder
	deleteHooks []DeleteHook
}

var _ Decks = (*Service)(nil)

func NewService(repo Repository, clock Clock, secret Secrets) *Service {
	return &Service{repo: repo, clock: clock, secret: secret, audit: audit.Discard}
}

func (s *Service) UseAudit(recorder audit.Recorder) {
	s.audit = recorder
}

func (s *Service) record(ctx context.Context, userID uuid.UUID, kind string, deck domain.Deck, data map[string]any) {
	if data == nil {
		data = map[string]any{}
	}

	data["name"] = deck.Name
	s.audit.Record(ctx, userID, kind, audit.Subject{Type: "deck", ID: deck.ID.String()}, data)
}

func (s *Service) recordFolder(ctx context.Context, userID uuid.UUID, kind string, folder domain.Folder) {
	s.audit.Record(ctx, userID, kind, audit.Subject{Type: "folder", ID: folder.ID.String()},
		map[string]any{"name": folder.Name})
}

func (s *Service) OnDelete(hook DeleteHook) {
	s.deleteHooks = append(s.deleteHooks, hook)
}

func (s *Service) now() time.Time {
	return s.clock().UTC().Truncate(time.Microsecond)
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, in DeckInput) (domain.Deck, error) {
	deck, err := domain.NewDeck(uuid.NewV7(), userID, in.Name, in.Description, s.now())
	if err != nil {
		return domain.Deck{}, err
	}

	if err := s.repo.Insert(ctx, deck); err != nil {
		return domain.Deck{}, fmt.Errorf("insert deck: %w", err)
	}

	decksCreated.Add(ctx, 1)
	s.record(ctx, userID, "deck_created", deck, nil)

	return deck, nil
}

func (s *Service) Get(ctx context.Context, userID, id uuid.UUID) (domain.Deck, error) {
	deck, err := s.repo.Get(ctx, userID, id)
	if err != nil {
		return domain.Deck{}, fmt.Errorf("get deck %s: %w", id, err)
	}

	return deck, nil
}

func (s *Service) List(ctx context.Context, userID uuid.UUID) ([]domain.Deck, error) {
	decks, err := s.repo.List(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list decks: %w", err)
	}

	return decks, nil
}

func (s *Service) Update(ctx context.Context, userID, id uuid.UUID, in DeckInput) (domain.Deck, error) {
	deck, err := s.repo.Get(ctx, userID, id)
	if err != nil {
		return domain.Deck{}, fmt.Errorf("get deck %s: %w", id, err)
	}

	if err := deck.Edit(in.Name, in.Description, s.now()); err != nil {
		return domain.Deck{}, err
	}

	if err := s.repo.Update(ctx, deck); err != nil {
		return domain.Deck{}, fmt.Errorf("update deck %s: %w", id, err)
	}

	s.record(ctx, userID, "deck_updated", deck, nil)

	return deck, nil
}

func (s *Service) Delete(ctx context.Context, userID, id uuid.UUID) (err error) {
	ctx, span := tracer.Start(ctx, "decks.Delete", trace.WithAttributes(attribute.String("mneme.deck_id", id.String())))
	defer func() { telemetry.End(span, err) }()

	deck, err := s.repo.Get(ctx, userID, id)
	if err != nil {
		return fmt.Errorf("get deck %s: %w", id, err)
	}

	for _, hook := range s.deleteHooks {
		if err := hook(ctx, userID, id); err != nil {
			return fmt.Errorf("release deck %s: %w", id, err)
		}
	}

	if err := s.repo.Delete(ctx, userID, id); err != nil {
		return fmt.Errorf("delete deck %s: %w", id, err)
	}

	decksDeleted.Add(ctx, 1)
	slog.InfoContext(ctx, "deck deleted", "deck_id", id.String())
	s.record(ctx, userID, "deck_deleted", deck, nil)

	return nil
}

func (s *Service) Exists(ctx context.Context, userID, id uuid.UUID) (bool, error) {
	ok, err := s.repo.Exists(ctx, userID, id)
	if err != nil {
		return false, fmt.Errorf("check deck %s: %w", id, err)
	}

	return ok, nil
}

func (s *Service) SetVisibility(ctx context.Context, userID, id uuid.UUID, v domain.Visibility) (domain.Deck, error) {
	deck, err := s.repo.Get(ctx, userID, id)
	if err != nil {
		return domain.Deck{}, fmt.Errorf("get deck %s: %w", id, err)
	}

	if err := deck.SetVisibility(v, s.secret()+s.secret(), s.now()); err != nil {
		return domain.Deck{}, err
	}

	if err := s.repo.Update(ctx, deck); err != nil {
		return domain.Deck{}, fmt.Errorf("update deck %s: %w", id, err)
	}

	visibility.Add(ctx, 1, metric.WithAttributes(attribute.String("mneme.visibility", string(v))))
	slog.InfoContext(ctx, "deck visibility changed", "deck_id", id.String(), "visibility", string(v))
	s.record(ctx, userID, "deck_visibility_changed", deck, map[string]any{"visibility": string(v)})

	return deck, nil
}

func (s *Service) RotateShareLink(ctx context.Context, userID, id uuid.UUID) (domain.Deck, error) {
	deck, err := s.repo.Get(ctx, userID, id)
	if err != nil {
		return domain.Deck{}, fmt.Errorf("get deck %s: %w", id, err)
	}

	if err := deck.RotateShareToken(s.secret()+s.secret(), s.now()); err != nil {
		return domain.Deck{}, err
	}

	if err := s.repo.Update(ctx, deck); err != nil {
		return domain.Deck{}, fmt.Errorf("update deck %s: %w", id, err)
	}

	s.record(ctx, userID, "deck_share_link_rotated", deck, nil)

	return deck, nil
}

func (s *Service) Public(ctx context.Context, id uuid.UUID) (domain.Deck, error) {
	deck, err := s.repo.GetPublic(ctx, id)
	if err != nil {
		return domain.Deck{}, fmt.Errorf("get public deck %s: %w", id, err)
	}

	return deck, nil
}

func (s *Service) Shared(ctx context.Context, token string) (domain.Deck, error) {
	if len(token) < minShareTokenLength || len(token) > maxShareTokenLength {
		return domain.Deck{}, domain.ErrNotFound
	}

	deck, err := s.repo.GetShared(ctx, token)
	if err != nil {
		return domain.Deck{}, fmt.Errorf("get shared deck: %w", err)
	}

	return deck, nil
}

func (s *Service) ListPublic(ctx context.Context, query string, limit, offset int) ([]domain.Deck, error) {
	decks, err := s.repo.ListPublic(ctx, strings.TrimSpace(query), limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list public decks: %w", err)
	}

	return decks, nil
}

func (s *Service) CreateCopy(ctx context.Context, userID uuid.UUID, source domain.Deck) (domain.Deck, error) {
	deck, err := domain.NewCopy(uuid.NewV7(), userID, source, s.now())
	if err != nil {
		return domain.Deck{}, err
	}

	if err := s.repo.Insert(ctx, deck); err != nil {
		return domain.Deck{}, fmt.Errorf("insert deck copy: %w", err)
	}

	s.record(ctx, userID, "deck_copied", deck, map[string]any{"originDeckId": source.ID.String()})

	return deck, nil
}

func (s *Service) CountCopy(ctx context.Context, sourceID uuid.UUID) error {
	if err := s.repo.IncrementCopies(ctx, sourceID); err != nil {
		return fmt.Errorf("count copy of deck %s: %w", sourceID, err)
	}

	decksCopied.Add(ctx, 1)

	return nil
}

const maxFolders = 500

func (s *Service) MoveDeck(ctx context.Context, userID, id uuid.UUID, folderID *uuid.UUID) (domain.Deck, error) {
	if folderID != nil {
		folders, err := s.repo.ListFolders(ctx, userID)
		if err != nil {
			return domain.Deck{}, err
		}

		if !slices.ContainsFunc(folders, func(f domain.Folder) bool { return f.ID == *folderID }) {
			return domain.Deck{}, domain.ErrFolderNotFound
		}
	}

	if err := s.repo.MoveDeck(ctx, userID, id, folderID, s.now()); err != nil {
		return domain.Deck{}, err
	}

	deck, err := s.repo.Get(ctx, userID, id)
	if err != nil {
		return domain.Deck{}, err
	}

	folder := ""
	if folderID != nil {
		folder = folderID.String()
	}

	s.record(ctx, userID, "deck_moved", deck, map[string]any{"folderId": folder})

	return deck, nil
}

func (s *Service) SetAILock(ctx context.Context, userID, id uuid.UUID, locked bool) (domain.Deck, error) {
	if err := s.repo.SetAILock(ctx, userID, id, locked); err != nil {
		return domain.Deck{}, err
	}

	slog.InfoContext(ctx, "deck ai lock changed", "deck_id", id.String(), "locked", locked)

	deck, err := s.repo.Get(ctx, userID, id)
	if err != nil {
		return domain.Deck{}, err
	}

	s.record(ctx, userID, "deck_ai_lock_changed", deck, map[string]any{"locked": locked})

	return deck, nil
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

	s.recordFolder(ctx, userID, "folder_created", folder)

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

	s.recordFolder(ctx, userID, "folder_updated", folder)

	return folder, nil
}

func (s *Service) DeleteFolder(ctx context.Context, userID, id uuid.UUID) error {
	if err := s.repo.DeleteFolder(ctx, userID, id); err != nil {
		return err
	}

	s.audit.Record(ctx, userID, "folder_deleted", audit.Subject{Type: "folder", ID: id.String()}, nil)

	return nil
}

func (s *Service) DeleteUserFolders(ctx context.Context, userID uuid.UUID) (int, error) {
	return s.repo.DeleteUserFolders(ctx, userID)
}
