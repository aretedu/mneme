package usecase

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"time"
	"uuid"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	"github.com/aretedu/mneme/internal/cards/cards/domain"
	"github.com/aretedu/mneme/internal/cards/content"
	"github.com/aretedu/mneme/kit/audit"
	"github.com/aretedu/mneme/kit/telemetry"
)

const instrumentation = "github.com/aretedu/mneme/internal/cards/cards"

var (
	tracer       = telemetry.Tracer(instrumentation)
	cardsCreated = telemetry.Counter(instrumentation, "mneme.cards.created", "{card}", "Cards created")
	cardsDeleted = telemetry.Counter(
		instrumentation, "mneme.cards.deleted", "{card}", "Cards deleted, alone or with their deck",
	)
	imagesStored = telemetry.Counter(instrumentation, "mneme.cards.images_stored", "{image}", "Card images uploaded")
)

type Service struct {
	repo        Repository
	decks       Decks
	files       Files
	images      ImageProcessor
	clock       Clock
	plugins     content.Plugins
	audit       audit.Recorder
	deleteHooks []DeleteHook
}

var _ Cards = (*Service)(nil)

func NewService(
	repo Repository, decks Decks, files Files, images ImageProcessor, clock Clock, plugins content.Plugins,
) *Service {
	return &Service{
		repo: repo, decks: decks, files: files, images: images, clock: clock, plugins: plugins, audit: audit.Discard,
	}
}

func (s *Service) UseAudit(recorder audit.Recorder) {
	s.audit = recorder
}

func (s *Service) recordCard(ctx context.Context, userID uuid.UUID, kind string, cardID, deckID uuid.UUID) {
	s.audit.Record(ctx, userID, kind, audit.Subject{Type: "card", ID: cardID.String()},
		map[string]any{"deckId": deckID.String()})
}

func (s *Service) recordDeck(
	ctx context.Context, userID uuid.UUID, kind string, deckID uuid.UUID, data map[string]any,
) {
	s.audit.Record(ctx, userID, kind, audit.Subject{Type: "deck", ID: deckID.String()}, data)
}

func (s *Service) build(
	id, userID, deckID uuid.UUID, title, body string, front, back *content.Document, now time.Time,
) (domain.Card, error) {
	in := CardInput{Title: title, Content: body, Front: front, Back: back}
	if !in.Rich() {
		return domain.NewCard(id, userID, deckID, title, body, now)
	}

	return domain.NewRichCard(id, userID, deckID, in.Sides(), s.plugins, now)
}

func (s *Service) edit(
	card *domain.Card, deckID uuid.UUID, title, body string, front, back *content.Document, now time.Time,
) error {
	in := CardInput{Title: title, Content: body, Front: front, Back: back}
	if !in.Rich() {
		return card.Edit(deckID, title, body, now)
	}

	return card.EditRich(deckID, in.Sides(), s.plugins, now)
}

func (s *Service) OnDelete(hook DeleteHook) {
	s.deleteHooks = append(s.deleteHooks, hook)
}

func (s *Service) now() time.Time {
	return s.clock().UTC().Truncate(time.Microsecond)
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, in CardInput) (domain.Card, error) {
	card, err := s.build(uuid.NewV7(), userID, in.DeckID, in.Title, in.Content, in.Front, in.Back, s.now())
	if err != nil {
		return domain.Card{}, err
	}

	if err := s.requireDeck(ctx, userID, card.DeckID); err != nil {
		return domain.Card{}, err
	}

	if err := s.repo.Insert(ctx, card); err != nil {
		return domain.Card{}, fmt.Errorf("insert card: %w", err)
	}

	cardsCreated.Add(ctx, 1)
	s.recordCard(ctx, userID, "card_created", card.ID, card.DeckID)

	return card, nil
}

func (s *Service) Get(ctx context.Context, userID, id uuid.UUID) (domain.Card, error) {
	card, err := s.repo.Get(ctx, userID, id)
	if err != nil {
		return domain.Card{}, fmt.Errorf("get card %s: %w", id, err)
	}

	return card, nil
}

func (s *Service) List(ctx context.Context, userID uuid.UUID, filter ListFilter) ([]domain.Card, error) {
	cards, err := s.repo.List(ctx, userID, filter)
	if err != nil {
		return nil, fmt.Errorf("list cards: %w", err)
	}

	return cards, nil
}

func (s *Service) Update(ctx context.Context, userID, id uuid.UUID, in CardInput) (domain.Card, error) {
	card, err := s.repo.Get(ctx, userID, id)
	if err != nil {
		return domain.Card{}, fmt.Errorf("get card %s: %w", id, err)
	}

	previousDeck := card.DeckID

	if err := s.edit(&card, in.DeckID, in.Title, in.Content, in.Front, in.Back, s.now()); err != nil {
		return domain.Card{}, err
	}

	if card.DeckID != previousDeck {
		if err := s.requireDeck(ctx, userID, card.DeckID); err != nil {
			return domain.Card{}, err
		}
	}

	if err := s.repo.Update(ctx, card); err != nil {
		return domain.Card{}, fmt.Errorf("update card %s: %w", id, err)
	}

	s.recordCard(ctx, userID, "card_updated", card.ID, card.DeckID)

	return card, nil
}

func (s *Service) MoveMany(
	ctx context.Context, userID, fromDeckID, toDeckID uuid.UUID, cardIDs []uuid.UUID,
) (int, error) {
	if len(cardIDs) == 0 || fromDeckID == toDeckID {
		return 0, nil
	}

	if err := s.requireDeck(ctx, userID, toDeckID); err != nil {
		return 0, err
	}

	moved, err := s.repo.MoveToDeck(ctx, userID, fromDeckID, toDeckID, cardIDs, s.now())
	if err != nil {
		return 0, err
	}

	s.recordDeck(ctx, userID, "cards_moved", toDeckID, map[string]any{"from_deck": fromDeckID.String(), "cards": moved})

	return moved, nil
}

func (s *Service) Delete(ctx context.Context, userID, id uuid.UUID) error {
	if err := s.runDeleteHooks(ctx, userID, []uuid.UUID{id}); err != nil {
		return err
	}

	images, err := s.repo.ImagesOf(ctx, []uuid.UUID{id})
	if err != nil {
		return fmt.Errorf("list images of card %s: %w", id, err)
	}

	if err := s.repo.Delete(ctx, userID, id); err != nil {
		return fmt.Errorf("delete card %s: %w", id, err)
	}

	var files []uuid.UUID

	for _, image := range images {
		if image.UserID == userID {
			files = append(files, image.FileID)
		}
	}

	s.dropFiles(ctx, userID, files)
	cardsDeleted.Add(ctx, 1, metric.WithAttributes(attribute.Bool("mneme.with_deck", false)))
	slog.InfoContext(ctx, "card deleted", "card_id", id.String())
	s.audit.Record(ctx, userID, "card_deleted", audit.Subject{Type: "card", ID: id.String()}, nil)

	return nil
}

func (s *Service) DeleteByDeck(ctx context.Context, userID, deckID uuid.UUID) (err error) {
	ctx, span := tracer.Start(ctx, "cards.DeleteByDeck",
		trace.WithAttributes(attribute.String("mneme.deck_id", deckID.String())))
	defer func() { telemetry.End(span, err) }()

	ids, err := s.repo.ListIDsByDeck(ctx, userID, deckID)
	if err != nil {
		return fmt.Errorf("list cards of deck %s: %w", deckID, err)
	}

	if len(ids) == 0 {
		return nil
	}

	if err := s.runDeleteHooks(ctx, userID, ids); err != nil {
		return err
	}

	files, err := s.repo.ImageFilesByDeck(ctx, userID, deckID)
	if err != nil {
		return fmt.Errorf("list image files of deck %s: %w", deckID, err)
	}

	if err := s.repo.DeleteByDeck(ctx, userID, deckID); err != nil {
		return fmt.Errorf("delete cards of deck %s: %w", deckID, err)
	}

	s.dropFiles(ctx, userID, files)
	span.SetAttributes(attribute.Int("mneme.cards", len(ids)))
	cardsDeleted.Add(ctx, int64(len(ids)), metric.WithAttributes(attribute.Bool("mneme.with_deck", true)))
	slog.InfoContext(ctx, "deck cards deleted", "deck_id", deckID.String(), "cards", len(ids))

	return nil
}

func (s *Service) requireDeck(ctx context.Context, userID, deckID uuid.UUID) error {
	ok, err := s.decks.Exists(ctx, userID, deckID)
	if err != nil {
		return fmt.Errorf("check deck %s: %w", deckID, err)
	}

	if !ok {
		return &domain.ValidationError{Message: "deck not found"}
	}

	return nil
}

func (s *Service) runDeleteHooks(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) error {
	for _, hook := range s.deleteHooks {
		if err := hook(ctx, userID, ids); err != nil {
			return fmt.Errorf("release cards: %w", err)
		}
	}

	return nil
}

func (s *Service) SetImage(ctx context.Context, userID, cardID uuid.UUID, r io.Reader) (_ domain.Card, err error) {
	ctx, span := tracer.Start(ctx, "cards.SetImage")
	defer func() { telemetry.End(span, err) }()

	card, err := s.repo.Get(ctx, userID, cardID)
	if err != nil {
		return domain.Card{}, fmt.Errorf("get card %s: %w", cardID, err)
	}

	picture, err := s.images.Normalize(r)
	if err != nil {
		return domain.Card{}, err
	}

	image, err := s.storeImage(ctx, userID, card, picture)
	if err != nil {
		return domain.Card{}, err
	}

	previous, err := s.repo.ReplaceImage(ctx, image)
	if err != nil {
		s.dropFiles(ctx, userID, []uuid.UUID{image.FileID})
		return domain.Card{}, fmt.Errorf("save image of card %s: %w", cardID, err)
	}

	if previous != nil {
		s.dropFiles(ctx, userID, []uuid.UUID{previous.FileID})
	}

	imagesStored.Add(ctx, 1)
	card.Image = &image
	s.recordCard(ctx, userID, "card_image_set", card.ID, card.DeckID)

	return card, nil
}

func (s *Service) RemoveImage(ctx context.Context, userID, cardID uuid.UUID) error {
	card, err := s.repo.Get(ctx, userID, cardID)
	if err != nil {
		return fmt.Errorf("get card %s: %w", cardID, err)
	}

	image, err := s.repo.RemoveImage(ctx, userID, cardID)
	if err != nil {
		return fmt.Errorf("remove image of card %s: %w", cardID, err)
	}

	s.dropFiles(ctx, userID, []uuid.UUID{image.FileID})
	s.recordCard(ctx, userID, "card_image_removed", card.ID, card.DeckID)

	return nil
}

func (s *Service) ReleaseFiles(ctx context.Context, userID uuid.UUID, fileIDs []uuid.UUID) (int, error) {
	if len(fileIDs) == 0 {
		return 0, nil
	}

	released, err := s.repo.ReleaseFiles(ctx, userID, fileIDs)
	if err != nil {
		return 0, err
	}

	slog.InfoContext(ctx, "card images released", "files", len(fileIDs), "released", released)

	return released, nil
}

func (s *Service) OpenImage(ctx context.Context, userID, cardID uuid.UUID) (io.ReadCloser, domain.Image, error) {
	card, err := s.repo.Get(ctx, userID, cardID)
	if err != nil {
		return nil, domain.Image{}, fmt.Errorf("get card %s: %w", cardID, err)
	}

	return s.open(ctx, card)
}

func (s *Service) DeckCard(ctx context.Context, deckID, cardID uuid.UUID) (domain.Card, error) {
	card, err := s.repo.GetInDeck(ctx, deckID, cardID)
	if err != nil {
		return domain.Card{}, fmt.Errorf("get card %s of deck %s: %w", cardID, deckID, err)
	}

	return card, nil
}

func (s *Service) OpenDeckImage(ctx context.Context, deckID, cardID uuid.UUID) (io.ReadCloser, domain.Image, error) {
	card, err := s.DeckCard(ctx, deckID, cardID)
	if err != nil {
		return nil, domain.Image{}, err
	}

	return s.open(ctx, card)
}

func (s *Service) ListDeck(ctx context.Context, deckID uuid.UUID) ([]domain.Card, error) {
	cards, err := s.repo.ListDeck(ctx, deckID)
	if err != nil {
		return nil, fmt.Errorf("list cards of deck %s: %w", deckID, err)
	}

	return cards, nil
}

func (s *Service) CountByDecks(ctx context.Context, deckIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	if len(deckIDs) == 0 {
		return map[uuid.UUID]int{}, nil
	}

	counts, err := s.repo.CountByDecks(ctx, deckIDs)
	if err != nil {
		return nil, fmt.Errorf("count cards: %w", err)
	}

	return counts, nil
}

func (s *Service) CreateMany(ctx context.Context, userID, deckID uuid.UUID, items []NewCard) (_ int, err error) {
	ctx, span := tracer.Start(ctx, "cards.CreateMany", trace.WithAttributes(attribute.Int("mneme.cards", len(items))))
	defer func() { telemetry.End(span, err) }()

	if err := s.requireDeck(ctx, userID, deckID); err != nil {
		return 0, err
	}

	now := s.now()

	cards := make([]domain.Card, 0, len(items))
	for i, item := range items {
		card, err := s.build(uuid.NewV7(), userID, deckID, item.Title, item.Content, item.Front, item.Back,
			now.Add(time.Duration(i)*time.Microsecond))
		if err != nil {
			return 0, &domain.ValidationError{Message: fmt.Sprintf("card %d: %s", i+1, err.Error())}
		}

		cards = append(cards, card)
	}

	var stored []uuid.UUID

	defer func() {
		if err != nil {
			s.dropFiles(context.WithoutCancel(ctx), userID, stored)
		}
	}()

	for i, item := range items {
		if item.Image == nil {
			continue
		}

		image, err := s.storeImage(ctx, userID, cards[i], *item.Image)
		if err != nil {
			return 0, err
		}

		stored = append(stored, image.FileID)
		cards[i].Image = &image
	}

	if err := s.repo.InsertMany(ctx, cards); err != nil {
		return 0, fmt.Errorf("insert cards: %w", err)
	}

	cardsCreated.Add(ctx, int64(len(cards)))
	s.recordDeck(ctx, userID, "cards_added", deckID, map[string]any{"count": len(cards)})

	return len(cards), nil
}

func (s *Service) ApplyDeck(ctx context.Context, userID, deckID uuid.UUID, changes DeckChanges) (err error) {
	ctx, span := tracer.Start(ctx, "cards.ApplyDeck", trace.WithAttributes(
		attribute.String("mneme.deck_id", deckID.String()),
		attribute.Int("mneme.created", len(changes.Create)),
		attribute.Int("mneme.updated", len(changes.Update)),
		attribute.Int("mneme.deleted", len(changes.Delete)),
	))
	defer func() { telemetry.End(span, err) }()

	if err := s.requireDeck(ctx, userID, deckID); err != nil {
		return err
	}

	current, err := s.repo.List(ctx, userID, ListFilter{DeckID: &deckID})
	if err != nil {
		return fmt.Errorf("list cards of deck %s: %w", deckID, err)
	}

	byID := make(map[uuid.UUID]domain.Card, len(current))
	for _, card := range current {
		byID[card.ID] = card
	}

	inDeck := func(ids ...uuid.UUID) error {
		for _, id := range ids {
			if _, ok := byID[id]; !ok {
				return &domain.ValidationError{Message: fmt.Sprintf("card %s is not in this deck", id)}
			}
		}

		return nil
	}
	if err := inDeck(changes.Delete...); err != nil {
		return err
	}

	if err := inDeck(changes.DropImages...); err != nil {
		return err
	}

	now := s.now()

	updates := make([]domain.Card, 0, len(changes.Update))
	for _, edit := range changes.Update {
		if err := inDeck(edit.ID); err != nil {
			return err
		}

		card := byID[edit.ID]
		if err := s.edit(&card, deckID, edit.Title, edit.Content, edit.Front, edit.Back, now); err != nil {
			return err
		}

		updates = append(updates, card)
	}

	inserts := make([]domain.Card, 0, len(changes.Create))
	for i, item := range changes.Create {
		card, err := s.build(uuid.NewV7(), userID, deckID, item.Title, item.Content, item.Front, item.Back,
			now.Add(time.Duration(i)*time.Microsecond))
		if err != nil {
			return err
		}

		inserts = append(inserts, card)
	}

	deleting := make(map[uuid.UUID]bool, len(changes.Delete))
	for _, id := range changes.Delete {
		deleting[id] = true
	}

	for _, item := range changes.Images {
		if err := inDeck(item.CardID); err != nil {
			return err
		}

		if deleting[item.CardID] {
			return &domain.ValidationError{
				Message: fmt.Sprintf("card %s is deleted and cannot take a photo", item.CardID),
			}
		}
	}

	var stored []uuid.UUID

	defer func() {
		if err != nil {
			s.dropFiles(context.WithoutCancel(ctx), userID, stored)
		}
	}()

	change := DeckChange{Inserts: inserts, Updates: updates, Deletes: changes.Delete, DropImages: changes.DropImages}
	for i, item := range changes.Create {
		if item.Image == nil {
			continue
		}

		image, err := s.storeImage(ctx, userID, inserts[i], *item.Image)
		if err != nil {
			return err
		}

		stored = append(stored, image.FileID)
		change.Images = append(change.Images, image)
	}

	for _, item := range changes.Images {
		image, err := s.storeImage(ctx, userID, byID[item.CardID], item.Picture)
		if err != nil {
			return err
		}

		stored = append(stored, image.FileID)

		change.Images = append(change.Images, image)
		if byID[item.CardID].Image != nil {
			change.DropImages = append(change.DropImages, item.CardID)
		}
	}

	if len(changes.Delete) > 0 {
		if err := s.runDeleteHooks(ctx, userID, changes.Delete); err != nil {
			return err
		}
	}

	files, err := s.repo.ApplyDeck(ctx, userID, change)
	if err != nil {
		return fmt.Errorf("apply changes to deck %s: %w", deckID, err)
	}

	s.dropFiles(ctx, userID, files)

	if len(inserts) > 0 {
		cardsCreated.Add(ctx, int64(len(inserts)))
	}

	if len(changes.Delete) > 0 {
		cardsDeleted.Add(ctx, int64(len(changes.Delete)),
			metric.WithAttributes(attribute.Bool("mneme.with_deck", false)))
	}

	if len(change.Images) > 0 {
		imagesStored.Add(ctx, int64(len(change.Images)))
	}

	slog.InfoContext(ctx, "deck changes applied",
		"deck_id", deckID.String(), "created", len(inserts), "updated", len(updates), "deleted", len(changes.Delete),
		"images_dropped", len(files), "images_stored", len(change.Images))
	s.recordDeck(ctx, userID, "deck_document_applied", deckID, map[string]any{
		"created": len(inserts), "updated": len(updates), "deleted": len(changes.Delete),
	})

	return nil
}

func (s *Service) CopyDeck(ctx context.Context, fromDeckID, toUserID, toDeckID uuid.UUID) (_ int, err error) {
	ctx, span := tracer.Start(ctx, "cards.CopyDeck")
	defer func() { telemetry.End(span, err) }()

	source, err := s.repo.ListDeck(ctx, fromDeckID)
	if err != nil {
		return 0, fmt.Errorf("list cards of deck %s: %w", fromDeckID, err)
	}

	now := s.now()
	copies := make([]domain.Card, 0, len(source))

	var stored []uuid.UUID

	defer func() {
		if err != nil {
			s.dropFiles(context.WithoutCancel(ctx), toUserID, stored)
		}
	}()

	for i, card := range source {
		front, back := card.Front, card.Back

		copied, err := s.build(uuid.NewV7(), toUserID, toDeckID, card.Title, card.Content, &front, &back,
			now.Add(time.Duration(i)*time.Microsecond))
		if err != nil {
			return 0, err
		}

		if card.Image != nil {
			fileID, err := s.files.Copy(ctx, card.Image.UserID, card.Image.FileID, toUserID, imageName(copied))
			if err != nil {
				return 0, fmt.Errorf("copy image of card %s: %w", card.ID, err)
			}

			image := domain.NewImage(uuid.NewV7(), copied.ID, toUserID, fileID, card.Image.ContentType,
				card.Image.Width, card.Image.Height, card.Image.Size, now)
			stored = append(stored, fileID)
			copied.Image = &image
		}

		copies = append(copies, copied)
	}

	if err := s.repo.InsertMany(ctx, copies); err != nil {
		return 0, fmt.Errorf("insert copied cards: %w", err)
	}

	cardsCreated.Add(ctx, int64(len(copies)))

	return len(copies), nil
}

func (s *Service) storeImage(
	ctx context.Context, userID uuid.UUID, card domain.Card, picture Picture,
) (domain.Image, error) {
	fileID, err := s.files.Store(ctx, userID, imageName(card), picture)
	if err != nil {
		return domain.Image{}, fmt.Errorf("store image: %w", err)
	}

	return domain.NewImage(uuid.NewV7(), card.ID, userID, fileID, picture.ContentType, picture.Width, picture.Height,
		int64(len(picture.Data)), s.now()), nil
}

func imageName(card domain.Card) string {
	return card.Title
}

func (s *Service) open(ctx context.Context, card domain.Card) (io.ReadCloser, domain.Image, error) {
	if card.Image == nil {
		return nil, domain.Image{}, domain.ErrImageNotFound
	}

	body, err := s.files.Open(ctx, card.Image.UserID, card.Image.FileID)
	if err != nil {
		return nil, domain.Image{}, fmt.Errorf("open image of card %s: %w", card.ID, err)
	}

	return body, *card.Image, nil
}

func (s *Service) dropFiles(ctx context.Context, userID uuid.UUID, fileIDs []uuid.UUID) {
	if len(fileIDs) == 0 {
		return
	}

	if err := s.files.Delete(ctx, userID, fileIDs); err != nil {
		slog.WarnContext(ctx, "image files left behind", "user_id", userID.String(), "files", len(fileIDs), "err", err)
	}
}
