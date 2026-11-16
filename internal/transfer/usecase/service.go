package usecase

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"
	"unicode"
	"uuid"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	"github.com/aretedu/mneme-cards/internal/content"
	"github.com/aretedu/mneme-cards/internal/transfer/format"
	"github.com/aretedu/mneme-kit/telemetry"
)

const (
	instrumentation = "github.com/aretedu/mneme-cards/internal/transfer"
	fallbackName    = "Imported deck"
	maxFilenameRune = 60
)

var (
	tracer   = telemetry.Tracer(instrumentation)
	imports  = telemetry.Counter(instrumentation, "mneme.transfer.imports", "{import}", "Deck imports by format and outcome")
	exported = telemetry.Counter(instrumentation, "mneme.transfer.exports", "{export}", "Deck exports by format")
)

type Service struct {
	decks   Decks
	cards   Cards
	images  Images
	limits  format.Limits
	slots   chan struct{}
	waitFor time.Duration
}

var _ Transfer = (*Service)(nil)

func NewService(decks Decks, cards Cards, images Images, limits format.Limits, concurrency int, waitFor time.Duration) *Service {
	return &Service{decks: decks, cards: cards, images: images, limits: limits, slots: make(chan struct{}, max(1, concurrency)), waitFor: waitFor}
}

func (s *Service) Limits() format.Limits {
	return s.limits
}

func (s *Service) Import(ctx context.Context, userID uuid.UUID, f Format, raw []byte, opts ImportOptions) (_ Imported, err error) {
	ctx, span := tracer.Start(ctx, "transfer.Import", trace.WithAttributes(attribute.String("mneme.format", string(f)), attribute.Int("mneme.bytes", len(raw))))
	defer func() {
		outcome := "ok"
		if err != nil {
			outcome = "rejected"
		}
		imports.Add(ctx, 1, metric.WithAttributes(attribute.String("mneme.format", string(f)), attribute.String("mneme.outcome", outcome)))
		telemetry.End(span, err)
	}()

	release, err := s.acquire(ctx)
	if err != nil {
		return Imported{}, err
	}
	defer release()

	doc, images, err := s.parse(f, raw, opts.Name)
	if err != nil {
		return Imported{}, err
	}
	doc, err = format.Validate(doc, s.limits, f == ZIP)
	if err != nil {
		return Imported{}, err
	}
	items, err := s.prepare(doc, images)
	if err != nil {
		return Imported{}, err
	}

	deck, created, err := s.target(ctx, userID, doc, opts)
	if err != nil {
		return Imported{}, err
	}
	count, err := s.cards.CreateMany(ctx, userID, deck.ID, items)
	if err != nil {
		if created {
			if cleanupErr := s.decks.Delete(context.WithoutCancel(ctx), userID, deck.ID); cleanupErr != nil {
				slog.WarnContext(ctx, "empty imported deck left behind", "deck_id", deck.ID.String(), "err", cleanupErr)
			}
		}
		return Imported{}, fmt.Errorf("create cards: %w", err)
	}
	span.SetAttributes(attribute.Int("mneme.cards", count))
	slog.InfoContext(ctx, "deck imported", "deck_id", deck.ID.String(), "format", string(f), "cards", count, "created", created)
	return Imported{DeckID: deck.ID, Cards: count, Created: created}, nil
}

func (s *Service) Export(ctx context.Context, userID, deckID uuid.UUID, f Format) (Export, error) {
	deck, err := s.decks.Get(ctx, userID, deckID)
	if err != nil {
		return Export{}, err
	}
	cards, err := s.cards.List(ctx, userID, deckID)
	if err != nil {
		return Export{}, fmt.Errorf("list cards: %w", err)
	}
	exported.Add(ctx, 1, metric.WithAttributes(attribute.String("mneme.format", string(f))))

	doc := format.Document{
		Format:  format.DocumentFormat,
		Version: format.DocumentVersion,
		Deck:    format.Deck{Name: deck.Name, Description: deck.Description},
		Cards:   make([]format.Card, 0, len(cards)),
	}
	var pictures []format.ArchiveImage
	for i, card := range cards {
		item := format.Card{Question: card.Title, Answer: card.Content}
		if f != CSV && f != TSV {
			item.Front, item.Back = richOnly(card.Front), richOnly(card.Back)
		}
		if f == ZIP && card.ImageType != "" {
			item.Image = fmt.Sprintf("images/%04d.%s", i+1, extension(card.ImageType))
			cardID := card.ID
			pictures = append(pictures, format.ArchiveImage{
				Name: item.Image,
				Open: func() (io.ReadCloser, error) { return s.cards.OpenImage(ctx, userID, cardID) },
			})
		}
		doc.Cards = append(doc.Cards, item)
	}

	name := filename(deck.Name)
	switch f {
	case CSV, TSV:
		comma, contentType := ',', "text/csv; charset=utf-8"
		if f == TSV {
			comma, contentType = '\t', "text/tab-separated-values; charset=utf-8"
		}
		return Export{Filename: name + "." + string(f), ContentType: contentType, Write: func(w io.Writer) error { return format.WriteDelimited(w, comma, doc.Cards) }}, nil
	case JSON:
		return Export{Filename: name + ".json", ContentType: "application/json", Write: func(w io.Writer) error { return format.WriteJSON(w, doc) }}, nil
	case YAML:
		return Export{Filename: name + ".yaml", ContentType: "application/yaml", Write: func(w io.Writer) error { return format.WriteYAML(w, doc) }}, nil
	case ZIP:
		return Export{Filename: name + ".zip", ContentType: "application/zip", Write: func(w io.Writer) error { return format.WriteArchive(w, doc, pictures) }}, nil
	}
	return Export{}, ErrUnsupported
}

func (s *Service) acquire(ctx context.Context) (func(), error) {
	timer := time.NewTimer(s.waitFor)
	defer timer.Stop()
	select {
	case s.slots <- struct{}{}:
		return func() { <-s.slots }, nil
	case <-timer.C:
		return nil, ErrBusy
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (s *Service) parse(f Format, raw []byte, name string) (format.Document, map[string][]byte, error) {
	switch f {
	case CSV, TSV:
		comma := ','
		if f == TSV {
			comma = '\t'
		}
		cards, err := format.ParseDelimited(raw, comma, s.limits)
		if err != nil {
			return format.Document{}, nil, err
		}
		return format.Document{Format: format.DocumentFormat, Version: format.DocumentVersion, Deck: format.Deck{Name: name}, Cards: cards}, nil, nil
	case JSON:
		doc, err := format.ParseJSON(raw, s.limits)
		return doc, nil, err
	case YAML:
		doc, err := format.ParseYAML(raw, s.limits)
		return doc, nil, err
	case ZIP:
		archive, err := format.ReadArchive(raw, s.limits)
		return archive.Document, archive.Images, err
	}
	return format.Document{}, nil, ErrUnsupported
}

func (s *Service) prepare(doc format.Document, images map[string][]byte) ([]NewCard, error) {
	normalized := map[string]*Picture{}
	var problems []string
	items := make([]NewCard, 0, len(doc.Cards))
	for i, card := range doc.Cards {
		item := NewCard{Title: card.Question, Content: card.Answer, Front: card.Front, Back: card.Back}
		if card.Image != "" {
			picture, done := normalized[card.Image]
			if !done {
				p, err := s.images.Normalize(bytes.NewReader(images[card.Image]))
				if err != nil {
					problems = append(problems, fmt.Sprintf("card %d: %s", i+1, err.Error()))
					normalized[card.Image] = nil
					continue
				}
				picture = &p
				normalized[card.Image] = picture
			}
			if picture == nil {
				problems = append(problems, fmt.Sprintf("card %d: image %s was rejected", i+1, card.Image))
				continue
			}
			item.Image = picture
		}
		items = append(items, item)
	}
	if len(problems) > 0 {
		return nil, &format.Error{Problems: problems}
	}
	return items, nil
}

func (s *Service) target(ctx context.Context, userID uuid.UUID, doc format.Document, opts ImportOptions) (Deck, bool, error) {
	if opts.DeckID != nil {
		deck, err := s.decks.Get(ctx, userID, *opts.DeckID)
		return deck, false, err
	}
	name := strings.TrimSpace(opts.Name)
	if name == "" {
		name = doc.Deck.Name
	}
	if name == "" {
		name = fallbackName
	}
	deck, err := s.decks.Create(ctx, userID, name, doc.Deck.Description)
	if err != nil {
		return Deck{}, false, fmt.Errorf("create deck: %w", err)
	}
	return deck, true, nil
}

func richOnly(doc content.Document) *content.Document {
	if content.IsPlain(doc) {
		return nil
	}
	return &doc
}

func extension(contentType string) string {
	if contentType == "image/png" {
		return "png"
	}
	return "jpg"
}

func filename(name string) string {
	var b strings.Builder
	count := 0
	lastDash := true
	for _, r := range name {
		if count >= maxFilenameRune {
			break
		}
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(unicode.ToLower(r))
			lastDash = false
			count++
		case !lastDash:
			b.WriteByte('-')
			lastDash = true
			count++
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "deck"
	}
	return out
}
