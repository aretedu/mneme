package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"sync"
	"time"
	"uuid"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/aretedu/mneme-audio/internal/lessons/config"
	"github.com/aretedu/mneme-audio/internal/lessons/domain"
	"github.com/aretedu/mneme-kit/telemetry"
)

const (
	instrumentation = "github.com/aretedu/mneme-audio/internal/lessons"
	listLimit       = 50
	progressEvery   = time.Second
	busyRetries     = 20
	busyBackoff     = 500 * time.Millisecond
)

var (
	tracer   = telemetry.Tracer(instrumentation)
	finished = telemetry.Counter(instrumentation, "mneme.audio.jobs", "{job}", "Audio jobs finished, by kind and status")
)

type Service struct {
	cfg     config.Config
	repo    Repository
	decks   Decks
	speech  Speech
	encoder Encoder
	files   Files
	clock   Clock
	wake    chan struct{}

	mu      sync.Mutex
	running map[uuid.UUID]runningJob
}

type runningJob struct {
	owner  uuid.UUID
	cancel context.CancelFunc
}

var _ Jobs = (*Service)(nil)

func NewService(cfg config.Config, repo Repository, decks Decks, speech Speech, encoder Encoder, files Files, clock Clock) *Service {
	return &Service{
		cfg:     cfg,
		repo:    repo,
		decks:   decks,
		speech:  speech,
		encoder: encoder,
		files:   files,
		clock:   clock,
		wake:    make(chan struct{}, 1),
		running: map[uuid.UUID]runningJob{},
	}
}

func (s *Service) now() time.Time {
	return s.clock().UTC().Truncate(time.Microsecond)
}

func (s *Service) CreateLesson(ctx context.Context, ownerID, deckID uuid.UUID, script domain.Script) (domain.Job, error) {
	script, err := script.Normalize(s.cfg.MaxCards)
	if err != nil {
		return domain.Job{}, err
	}
	if script.Order == domain.OrderShuffle && script.Seed == 0 {
		script.Seed = rand.Int64N(1<<53) + 1
	}
	if err := s.admit(ctx, ownerID, deckID); err != nil {
		return domain.Job{}, err
	}
	return s.enqueue(ctx, domain.NewLesson(uuid.NewV7(), ownerID, deckID, script, s.now()))
}

func (s *Service) CreateBundle(ctx context.Context, ownerID, deckID uuid.UUID, bundle domain.Bundle) (domain.Job, error) {
	bundle, err := bundle.Normalize()
	if err != nil {
		return domain.Job{}, err
	}
	if err := s.admit(ctx, ownerID, deckID); err != nil {
		return domain.Job{}, err
	}
	return s.enqueue(ctx, domain.NewBundle(uuid.NewV7(), ownerID, deckID, bundle, s.now()))
}

func (s *Service) Get(ctx context.Context, ownerID, id uuid.UUID) (domain.Job, error) {
	return s.repo.Get(ctx, ownerID, id)
}

func (s *Service) List(ctx context.Context, ownerID uuid.UUID) ([]domain.Job, error) {
	return s.repo.List(ctx, ownerID, listLimit)
}

func (s *Service) Remove(ctx context.Context, ownerID, id uuid.UUID) error {
	canceled, err := s.repo.Cancel(ctx, ownerID, id, s.now())
	if err != nil {
		return err
	}
	if canceled {
		s.mu.Lock()
		job, ok := s.running[id]
		s.mu.Unlock()
		if ok && job.owner == ownerID {
			job.cancel()
		}
		return nil
	}
	deleted, err := s.repo.Delete(ctx, ownerID, id)
	if err != nil {
		return err
	}
	if !deleted {
		return domain.ErrNotFound
	}
	return nil
}

func (s *Service) ReleaseFiles(ctx context.Context, ownerID uuid.UUID, fileIDs []uuid.UUID) (int, error) {
	if len(fileIDs) == 0 {
		return 0, nil
	}
	return s.repo.ReleaseFiles(ctx, ownerID, fileIDs, s.now())
}

func (s *Service) DeleteUserData(ctx context.Context, ownerID uuid.UUID) (int, error) {
	s.mu.Lock()
	for _, job := range s.running {
		if job.owner == ownerID {
			job.cancel()
		}
	}
	s.mu.Unlock()
	return s.repo.DeleteOwner(ctx, ownerID)
}

func (s *Service) admit(ctx context.Context, ownerID, deckID uuid.UUID) error {
	active, err := s.repo.CountActive(ctx, ownerID)
	if err != nil {
		return err
	}
	if active >= s.cfg.MaxActive {
		return domain.ErrTooManyJobs
	}
	if _, err := s.decks.Cards(ctx, ownerID, deckID, 1); err != nil {
		return err
	}
	return nil
}

func (s *Service) enqueue(ctx context.Context, job domain.Job) (domain.Job, error) {
	if err := s.repo.Insert(ctx, job); err != nil {
		return domain.Job{}, err
	}
	select {
	case s.wake <- struct{}{}:
	default:
	}
	slog.InfoContext(ctx, "audio job queued", "job_id", job.ID.String(), "kind", string(job.Kind), "deck_id", job.DeckID.String())
	return job, nil
}

func (s *Service) Run(ctx context.Context) error {
	if n, err := s.repo.Requeue(ctx, s.now()); err != nil {
		return fmt.Errorf("requeue interrupted jobs: %w", err)
	} else if n > 0 {
		slog.InfoContext(ctx, "interrupted audio jobs requeued", "jobs", n)
	}
	var wg sync.WaitGroup
	for range s.cfg.Workers {
		wg.Go(func() { s.work(ctx) })
	}
	wg.Wait()
	return nil
}

func (s *Service) work(ctx context.Context) {
	ticker := time.NewTicker(s.cfg.PollInterval)
	defer ticker.Stop()
	for {
		for {
			if ctx.Err() != nil {
				return
			}
			job, ok, err := s.repo.Claim(ctx, s.now())
			if err != nil {
				if ctx.Err() == nil {
					slog.ErrorContext(ctx, "claim audio job failed", "err", err)
				}
				break
			}
			if !ok {
				break
			}
			s.execute(ctx, job)
		}
		select {
		case <-ctx.Done():
			return
		case <-s.wake:
		case <-ticker.C:
		}
	}
}

func (s *Service) execute(parent context.Context, job domain.Job) {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	s.mu.Lock()
	s.running[job.ID] = runningJob{owner: job.OwnerID, cancel: cancel}
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.running, job.ID)
		s.mu.Unlock()
	}()

	ctx, span := tracer.Start(ctx, "lessons.execute")
	span.SetAttributes(attribute.String("mneme.job_id", job.ID.String()), attribute.String("mneme.kind", string(job.Kind)))
	var err error
	switch job.Kind {
	case domain.KindLesson:
		err = s.lesson(ctx, &job)
	case domain.KindBundle:
		err = s.bundle(ctx, &job)
	default:
		err = fmt.Errorf("unknown job kind %q", job.Kind)
	}
	telemetry.End(span, err)

	if parent.Err() != nil {
		return
	}
	if errors.Is(err, context.Canceled) {
		return
	}
	job.Status = domain.StatusDone
	job.Progress = 100
	if err != nil {
		job.Status = domain.StatusFailed
		job.Error = describe(err)
		slog.WarnContext(ctx, "audio job failed", "job_id", job.ID.String(), "err", err)
	}
	if finishErr := s.repo.Finish(context.WithoutCancel(ctx), job, s.now()); finishErr != nil {
		slog.ErrorContext(ctx, "finish audio job failed", "job_id", job.ID.String(), "err", finishErr)
	}
	finished.Add(ctx, 1, metric.WithAttributes(attribute.String("mneme.kind", string(job.Kind)), attribute.String("mneme.status", string(job.Status))))
}

func (s *Service) lesson(ctx context.Context, job *domain.Job) (err error) {
	script := *job.Script
	deck, err := s.decks.Cards(ctx, job.OwnerID, job.DeckID, script.Limit)
	if err != nil {
		return err
	}
	if len(deck.Cards) == 0 {
		return domain.ErrEmptyDeck
	}
	if job.Title == "" {
		job.Title = deck.Name
	}
	cards := order(deck.Cards, script)

	stream, err := s.encoder.Stream(ctx, Rate)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			stream.Abort()
		}
	}()

	cache := newClipCache(s.cfg.CacheSamples)
	limit := int(s.cfg.MaxDuration.Seconds() * Rate)
	written := 0
	write := func(samples []float32) error {
		written += len(samples)
		if written > limit {
			return fmt.Errorf("%w: more than %s", domain.ErrTooLong, s.cfg.MaxDuration)
		}
		return stream.Write(samples)
	}
	total := script.Repeat * len(cards)
	done := 0
	lastProgress := time.Now()
	spoke := false

	for pass := range script.Repeat {
		for i, card := range cards {
			for _, step := range script.Steps {
				for range step.Repeat {
					if step.Pause > 0 {
						if err := write(silence(step.Pause)); err != nil {
							return err
						}
						continue
					}
					side, fallback := card.Front, script.Front
					if step.Say == domain.Back {
						side, fallback = card.Back, script.Back
					}
					if side.Text == "" {
						continue
					}
					voice := first(step.Voice, fallback, side.Voice)
					audio, err := cache.get(voice, side.Text, func() (Audio, error) {
						return s.speech.Render(ctx, job.OwnerID, side.Text, voice)
					})
					if errors.Is(err, domain.ErrNothingToSay) {
						continue
					}
					if err != nil {
						return fmt.Errorf("card %d: %w", i+1, err)
					}
					if err := write(resample(audio, Rate).Samples); err != nil {
						return err
					}
					spoke = true
				}
			}
			if last := pass == script.Repeat-1 && i == len(cards)-1; !last && script.Gap > 0 {
				if err := write(silence(script.Gap)); err != nil {
					return err
				}
			}
			done++
			if time.Since(lastProgress) >= progressEvery {
				lastProgress = time.Now()
				s.progress(ctx, job.ID, done*99/total, 0)
			}
		}
	}
	if !spoke {
		return domain.ErrEmptyDeck
	}
	data, err := stream.Close()
	if err != nil {
		return err
	}
	fileID, err := s.files.Store(ctx, job.OwnerID, "Урок: "+job.Title, "audio/ogg", data)
	if err != nil {
		return err
	}
	job.FileID = &fileID
	job.DurationMs = int64(written) * 1000 / Rate
	slog.InfoContext(ctx, "audio lesson rendered", "job_id", job.ID.String(), "cards", len(cards), "seconds", job.DurationMs/1000, "bytes", len(data))
	return nil
}

func (s *Service) bundle(ctx context.Context, job *domain.Job) error {
	bundle := *job.Bundle
	deck, err := s.decks.Cards(ctx, job.OwnerID, job.DeckID, s.cfg.MaxCards)
	if err != nil {
		return err
	}
	if len(deck.Cards) == 0 {
		return domain.ErrEmptyDeck
	}
	job.Title = deck.Name
	lastProgress := time.Now()
	for i, card := range deck.Cards {
		for _, which := range bundle.Sides {
			side, fallback := card.Front, bundle.Front
			if which == domain.Back {
				side, fallback = card.Back, bundle.Back
			}
			if side.Text == "" {
				continue
			}
			err := s.speakWithRetry(ctx, job.OwnerID, side.Text, first(fallback, side.Voice), domain.SubjectOf(card.ID, which))
			if errors.Is(err, domain.ErrNothingToSay) {
				continue
			}
			if err != nil {
				return fmt.Errorf("card %d: %w", i+1, err)
			}
			job.Clips++
		}
		if time.Since(lastProgress) >= progressEvery {
			lastProgress = time.Now()
			s.progress(ctx, job.ID, (i+1)*99/len(deck.Cards), job.Clips)
		}
	}
	return nil
}

func (s *Service) speakWithRetry(ctx context.Context, owner uuid.UUID, text, voice, subject string) error {
	for attempt := 0; ; attempt++ {
		err := s.speech.Speak(ctx, owner, text, voice, subject)
		if !errors.Is(err, domain.ErrBusy) || attempt >= busyRetries {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(busyBackoff):
		}
	}
}

func (s *Service) progress(ctx context.Context, id uuid.UUID, progress, clips int) {
	if err := s.repo.Progress(context.WithoutCancel(ctx), id, min(progress, 99), clips, s.now()); err != nil {
		slog.WarnContext(ctx, "save audio job progress failed", "job_id", id.String(), "err", err)
	}
}

func describe(err error) string {
	for _, known := range []error{domain.ErrStorageFull, domain.ErrEmptyDeck, domain.ErrDeckNotFound, domain.ErrTooLong} {
		if errors.Is(err, known) {
			return err.Error()
		}
	}
	if v, ok := errors.AsType[*domain.ValidationError](err); ok {
		return v.Message
	}
	return "the audio could not be generated, try again later"
}

func order(cards []Card, script domain.Script) []Card {
	out := append([]Card(nil), cards...)
	switch script.Order {
	case domain.OrderReverse:
		for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
			out[i], out[j] = out[j], out[i]
		}
	case domain.OrderShuffle:
		r := rand.New(rand.NewPCG(uint64(script.Seed), uint64(script.Seed)>>7|1))
		r.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	}
	if len(out) > script.Limit {
		out = out[:script.Limit]
	}
	return out
}

func first(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func silence(seconds float64) []float32 {
	return make([]float32, int(seconds*Rate))
}

func resample(a Audio, rate int) Audio {
	if a.Rate == rate || a.Rate == 0 || len(a.Samples) == 0 {
		return a
	}
	n := int(int64(len(a.Samples)) * int64(rate) / int64(a.Rate))
	out := make([]float32, n)
	step := float64(a.Rate) / float64(rate)
	for i := range out {
		pos := float64(i) * step
		j := int(pos)
		next := min(j+1, len(a.Samples)-1)
		frac := float32(pos - float64(j))
		out[i] = a.Samples[j]*(1-frac) + a.Samples[next]*frac
	}
	return Audio{Samples: out, Rate: rate}
}

type clipCache struct {
	budget int
	used   int
	items  map[string]Audio
}

func newClipCache(budget int) *clipCache {
	return &clipCache{budget: budget, items: map[string]Audio{}}
}

func (c *clipCache) get(voice, text string, render func() (Audio, error)) (Audio, error) {
	key := voice + "\x00" + text
	if a, ok := c.items[key]; ok {
		return a, nil
	}
	a, err := render()
	if err != nil {
		return Audio{}, err
	}
	if c.used+len(a.Samples) <= c.budget {
		c.items[key] = a
		c.used += len(a.Samples)
	}
	return a, nil
}
