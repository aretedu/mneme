package usecase

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"time"
	"uuid"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	"github.com/aretedu/mneme-cards/internal/cards/domain"
	"github.com/aretedu/mneme-kit/telemetry"
)

const instrumentation = "github.com/aretedu/mneme-cards/internal/cards"

var (
	tracer       = telemetry.Tracer(instrumentation)
	cardsCreated = telemetry.Counter(instrumentation, "mneme.cards.created", "{card}", "Cards created")
	cardsDeleted = telemetry.Counter(instrumentation, "mneme.cards.deleted", "{card}", "Cards deleted, alone or with their deck")
	imagesStored = telemetry.Counter(instrumentation, "mneme.cards.images_stored", "{image}", "Card images uploaded")
)

type Service struct {
	repo        Repository
	decks       Decks
	blobs       Blobs
	images      ImageProcessor
	clock       Clock
	deleteHooks []DeleteHook
}

var _ Cards = (*Service)(nil)

func NewService(repo Repository, decks Decks, blobs Blobs, images ImageProcessor, clock Clock) *Service {
	return &Service{repo: repo, decks: decks, blobs: blobs, images: images, clock: clock}
}

func (s *Service) OnDelete(hook DeleteHook) {
	s.deleteHooks = append(s.deleteHooks, hook)
}

func (s *Service) now() time.Time {
	return s.clock().UTC().Truncate(time.Microsecond)
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, in CardInput) (domain.Card, error) {
	card, err := domain.NewCard(uuid.NewV7(), userID, in.DeckID, in.Title, in.Content, s.now())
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

	if err := card.Edit(in.DeckID, in.Title, in.Content, s.now()); err != nil {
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
	return card, nil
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
	for _, image := range images {
		if image.UserID == userID {
			s.dropBlob(ctx, image.ObjectKey)
		}
	}
	cardsDeleted.Add(ctx, 1, metric.WithAttributes(attribute.Bool("mneme.with_deck", false)))
	slog.InfoContext(ctx, "card deleted", "card_id", id.String())
	return nil
}

func (s *Service) DeleteByDeck(ctx context.Context, userID, deckID uuid.UUID) (err error) {
	ctx, span := tracer.Start(ctx, "cards.DeleteByDeck", trace.WithAttributes(attribute.String("mneme.deck_id", deckID.String())))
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
	keys, err := s.repo.ImageKeysByDeck(ctx, userID, deckID)
	if err != nil {
		return fmt.Errorf("list image keys of deck %s: %w", deckID, err)
	}
	if err := s.repo.DeleteByDeck(ctx, userID, deckID); err != nil {
		return fmt.Errorf("delete cards of deck %s: %w", deckID, err)
	}
	for _, key := range keys {
		s.dropBlob(ctx, key)
	}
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
	image, err := s.storeImage(ctx, userID, cardID, picture)
	if err != nil {
		return domain.Card{}, err
	}

	previous, err := s.repo.ReplaceImage(ctx, image)
	if err != nil {
		s.dropBlob(ctx, image.ObjectKey)
		return domain.Card{}, fmt.Errorf("save image of card %s: %w", cardID, err)
	}
	if previous != nil {
		s.dropBlob(ctx, previous.ObjectKey)
	}
	imagesStored.Add(ctx, 1)
	card.Image = &image
	return card, nil
}

func (s *Service) RemoveImage(ctx context.Context, userID, cardID uuid.UUID) error {
	if _, err := s.repo.Get(ctx, userID, cardID); err != nil {
		return fmt.Errorf("get card %s: %w", cardID, err)
	}
	image, err := s.repo.RemoveImage(ctx, userID, cardID)
	if err != nil {
		return fmt.Errorf("remove image of card %s: %w", cardID, err)
	}
	s.dropBlob(ctx, image.ObjectKey)
	return nil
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
		card, err := domain.NewCard(uuid.NewV7(), userID, deckID, item.Title, item.Content, now.Add(time.Duration(i)*time.Microsecond))
		if err != nil {
			return 0, &domain.ValidationError{Message: fmt.Sprintf("card %d: %s", i+1, err.Error())}
		}
		cards = append(cards, card)
	}

	var stored []string
	defer func() {
		if err != nil {
			for _, key := range stored {
				s.dropBlob(context.WithoutCancel(ctx), key)
			}
		}
	}()
	for i, item := range items {
		if item.Image == nil {
			continue
		}
		image, err := s.storeImage(ctx, userID, cards[i].ID, *item.Image)
		if err != nil {
			return 0, err
		}
		stored = append(stored, image.ObjectKey)
		cards[i].Image = &image
	}

	if err := s.repo.InsertMany(ctx, cards); err != nil {
		return 0, fmt.Errorf("insert cards: %w", err)
	}
	cardsCreated.Add(ctx, int64(len(cards)))
	return len(cards), nil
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
	var stored []string
	defer func() {
		if err != nil {
			for _, key := range stored {
				s.dropBlob(context.WithoutCancel(ctx), key)
			}
		}
	}()
	for i, card := range source {
		copied, err := domain.NewCard(uuid.NewV7(), toUserID, toDeckID, card.Title, card.Content, now.Add(time.Duration(i)*time.Microsecond))
		if err != nil {
			return 0, err
		}
		if card.Image != nil {
			image := domain.NewImage(uuid.NewV7(), copied.ID, toUserID, card.Image.ContentType, card.Image.Width, card.Image.Height, card.Image.Size, now)
			if err := s.blobs.Copy(ctx, card.Image.ObjectKey, image.ObjectKey); err != nil {
				return 0, fmt.Errorf("copy image of card %s: %w", card.ID, err)
			}
			stored = append(stored, image.ObjectKey)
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

func (s *Service) storeImage(ctx context.Context, userID, cardID uuid.UUID, picture Picture) (domain.Image, error) {
	image := domain.NewImage(uuid.NewV7(), cardID, userID, picture.ContentType, picture.Width, picture.Height, int64(len(picture.Data)), s.now())
	if err := s.blobs.Put(ctx, image.ObjectKey, bytes.NewReader(picture.Data), image.Size, image.ContentType); err != nil {
		return domain.Image{}, fmt.Errorf("store image: %w", err)
	}
	return image, nil
}

func (s *Service) open(ctx context.Context, card domain.Card) (io.ReadCloser, domain.Image, error) {
	if card.Image == nil {
		return nil, domain.Image{}, domain.ErrImageNotFound
	}
	body, err := s.blobs.Get(ctx, card.Image.ObjectKey)
	if err != nil {
		return nil, domain.Image{}, fmt.Errorf("open image of card %s: %w", card.ID, err)
	}
	return body, *card.Image, nil
}

func (s *Service) dropBlob(ctx context.Context, key string) {
	if err := s.blobs.Delete(ctx, key); err != nil {
		slog.WarnContext(ctx, "image object left behind", "key", key, "err", err)
	}
}
