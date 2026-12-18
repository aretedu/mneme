package usecase

import (
	"bytes"
	"context"
	"errors"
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

	"github.com/aretedu/mneme/internal/cards/content"
	"github.com/aretedu/mneme/internal/cards/transfer/format"
	"github.com/aretedu/mneme/kit/telemetry"
)

const (
	instrumentation = "github.com/aretedu/mneme/internal/cards/transfer"
	fallbackName    = "Imported deck"
	maxFilenameRune = 60
)

var (
	tracer   = telemetry.Tracer(instrumentation)
	imports  = telemetry.Counter(instrumentation, "mneme.transfer.imports", "{import}", "Deck imports by outcome")
	exported = telemetry.Counter(instrumentation, "mneme.transfer.exports", "{export}", "Deck exports")
)

type Service struct {
	decks   Decks
	cards   Cards
	images  Images
	review  ReviewSettings
	limits  format.Limits
	slots   chan struct{}
	waitFor time.Duration
}

var _ Transfer = (*Service)(nil)

func NewService(
	decks Decks, cards Cards, images Images, review ReviewSettings, limits format.Limits, concurrency int,
	waitFor time.Duration,
) *Service {
	return &Service{
		decks: decks, cards: cards, images: images, review: review, limits: limits,
		slots: make(chan struct{}, max(1, concurrency)), waitFor: waitFor,
	}
}

func (s *Service) Limits() format.Limits {
	return s.limits
}

func (s *Service) Import(
	ctx context.Context, userID uuid.UUID, raw []byte, opts ImportOptions,
) (_ Imported, err error) {
	ctx, span := tracer.Start(ctx, "transfer.Import", trace.WithAttributes(attribute.Int("mneme.bytes", len(raw))))

	defer func() {
		outcome := "ok"
		if err != nil {
			outcome = "rejected"
		}

		imports.Add(ctx, 1, metric.WithAttributes(attribute.String("mneme.outcome", outcome)))
		telemetry.End(span, err)
	}()

	release, err := s.acquire(ctx)
	if err != nil {
		return Imported{}, err
	}
	defer release()

	parsed, err := format.ParseJSON(raw, s.limits)
	if err != nil {
		return Imported{}, err
	}

	doc, err := format.Validate(parsed, s.limits)
	if err != nil {
		return Imported{}, err
	}

	var existing *Deck

	if opts.DeckID != nil {
		deck, err := s.decks.Get(ctx, userID, *opts.DeckID)
		if err != nil {
			return Imported{}, err
		}

		existing = &deck
	}

	refs := make([]format.ImageRef, len(doc.Cards))
	for i, card := range doc.Cards {
		refs[i] = card.Image
	}

	pictures, err := s.resolve(ctx, userID, refs)
	if err != nil {
		return Imported{}, err
	}

	items := make([]NewCard, 0, len(doc.Cards))
	for i, card := range doc.Cards {
		items = append(items, NewCard{
			Title: card.Question, Content: card.Answer, Front: card.Front, Back: card.Back, Image: pictures[i],
		})
	}

	created := existing == nil

	var deck Deck
	if existing != nil {
		deck = *existing
	} else if deck, err = s.create(ctx, userID, doc, opts); err != nil {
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
	slog.InfoContext(ctx, "deck imported", "deck_id", deck.ID.String(), "cards", count, "created", created)

	return Imported{DeckID: deck.ID, Cards: count, Created: created}, nil
}

func (s *Service) Export(ctx context.Context, userID, deckID uuid.UUID) (Export, error) {
	state, err := s.load(ctx, userID, deckID)
	if err != nil {
		return Export{}, err
	}

	exported.Add(ctx, 1)
	doc := render(state, false)

	return Export{
		Filename:    filename(state.deck.Name) + ".json",
		ContentType: "application/json",
		Write:       func(w io.Writer) error { return format.WriteJSON(w, doc) },
	}, nil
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

func (s *Service) resolve(ctx context.Context, userID uuid.UUID, refs []format.ImageRef) ([]*Picture, error) {
	type result struct {
		picture *Picture
		problem string
	}
	done := map[format.ImageRef]result{}
	out := make([]*Picture, len(refs))

	var problems []string

	for i, ref := range refs {
		if ref.Empty() {
			continue
		}

		r, ok := done[ref]
		if !ok {
			picture, err := s.picture(ctx, userID, ref)
			if problem, ok := errors.AsType[*ImageProblemError](err); ok {
				r = result{problem: fmt.Sprintf("image %s: %s", ref.String(), problem.Message)}
			} else if err != nil {
				return nil, fmt.Errorf("resolve image: %w", err)
			} else {
				r = result{picture: &picture}
			}

			done[ref] = r
		}

		if r.problem != "" {
			problems = append(problems, fmt.Sprintf("card %d: %s", i+1, r.problem))
			continue
		}

		out[i] = r.picture
	}

	if len(problems) > 0 {
		return nil, &format.Error{Problems: problems}
	}

	return out, nil
}

func (s *Service) picture(ctx context.Context, userID uuid.UUID, ref format.ImageRef) (Picture, error) {
	if ref.URL != "" {
		data, err := s.images.Download(ctx, ref.URL)
		if err != nil {
			return Picture{}, err
		}

		return s.images.Normalize(bytes.NewReader(data))
	}

	body, err := s.images.OpenLibrary(ctx, userID, ref.File)
	if err != nil {
		return Picture{}, err
	}
	defer body.Close()

	return s.images.Normalize(io.LimitReader(body, s.limits.MaxImageBytes+1))
}

func (s *Service) create(ctx context.Context, userID uuid.UUID, doc format.Edit, opts ImportOptions) (Deck, error) {
	name := strings.TrimSpace(opts.Name)
	if name == "" {
		name = doc.Name
	}

	if name == "" {
		name = fallbackName
	}

	deck, err := s.decks.Create(ctx, userID, name, doc.Description, opts.FolderID)
	if err != nil {
		return Deck{}, fmt.Errorf("create deck: %w", err)
	}

	return deck, nil
}

func richOnly(doc content.Document) *content.Document {
	if content.IsPlain(doc) {
		return nil
	}

	return &doc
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
