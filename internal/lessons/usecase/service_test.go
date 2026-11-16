package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-audio/internal/lessons/config"
	"github.com/aretedu/mneme-audio/internal/lessons/domain"
	"github.com/aretedu/mneme-audio/internal/lessons/usecase"
	"github.com/aretedu/mneme-audio/internal/lessons/usecase/mocks"
)

var (
	owner = uuid.NewV7()
	deck  = uuid.NewV7()
	now   = time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC)
)

type fixture struct {
	svc     *usecase.Service
	repo    *mocks.MockRepository
	decks   *mocks.MockDecks
	speech  *mocks.MockSpeech
	encoder *mocks.MockEncoder
	stream  *mocks.MockStream
	files   *mocks.MockFiles
}

func newFixture(t *testing.T, cfg config.Config) fixture {
	t.Helper()
	f := fixture{
		repo:    mocks.NewMockRepository(t),
		decks:   mocks.NewMockDecks(t),
		speech:  mocks.NewMockSpeech(t),
		encoder: mocks.NewMockEncoder(t),
		stream:  mocks.NewMockStream(t),
		files:   mocks.NewMockFiles(t),
	}
	f.svc = usecase.NewService(cfg, f.repo, f.decks, f.speech, f.encoder, f.files, func() time.Time { return now })
	return f
}

func defaultConfig() config.Config {
	return config.Config{DatabaseURL: "x", Workers: 1, PollInterval: 10 * time.Millisecond, MaxCards: 100, MaxDuration: time.Hour, MaxActive: 2, MaxBodyBytes: 1, CacheSamples: 1_000_000}
}

func seconds(s float64) usecase.Audio {
	return usecase.Audio{Samples: make([]float32, int(s*usecase.Rate)), Rate: usecase.Rate}
}

func twoCards() usecase.Deck {
	return usecase.Deck{Name: "Тварини", Cards: []usecase.Card{
		{ID: uuid.NewV7(), Front: usecase.Side{Text: "cat"}, Back: usecase.Side{Text: "кіт", Voice: "voice:uk-mykyta"}},
		{ID: uuid.NewV7(), Front: usecase.Side{Text: "dog"}, Back: usecase.Side{Text: ""}},
	}}
}

func run(t *testing.T, f fixture, job domain.Job) domain.Job {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	var finished domain.Job
	f.repo.EXPECT().Requeue(mock.Anything, now).Return(0, nil).Once()
	f.repo.EXPECT().Claim(mock.Anything, now).Return(job, true, nil).Once()
	f.repo.EXPECT().Claim(mock.Anything, now).Return(domain.Job{}, false, nil).Maybe()
	f.repo.EXPECT().Progress(mock.Anything, job.ID, mock.Anything, mock.Anything, now).Return(nil).Maybe()
	f.repo.EXPECT().Finish(mock.Anything, mock.Anything, now).Run(func(_ context.Context, j domain.Job, _ time.Time) {
		finished = j
		cancel()
	}).Return(nil).Once()
	done := make(chan error)
	go func() { done <- f.svc.Run(ctx) }()
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("job did not finish")
	}
	return finished
}

func TestLessonRendersStepsRepeatsAndGaps(t *testing.T) {
	f := newFixture(t, defaultConfig())
	script, err := domain.Script{Repeat: 2, Gap: 1, Front: "voice:en-joe", Steps: []domain.Step{{Say: domain.Front, Repeat: 2}, {Pause: 0.5}, {Say: domain.Back}}}.Normalize(100)
	require.NoError(t, err)
	job := domain.NewLesson(uuid.NewV7(), owner, deck, script, now)
	f.decks.EXPECT().Cards(mock.Anything, owner, deck, 100).Return(twoCards(), nil).Once()
	f.encoder.EXPECT().Stream(mock.Anything, usecase.Rate).Return(f.stream, nil).Once()
	f.speech.EXPECT().Render(mock.Anything, owner, "cat", "voice:en-joe").Return(seconds(1), nil).Once()
	f.speech.EXPECT().Render(mock.Anything, owner, "dog", "voice:en-joe").Return(seconds(1), nil).Once()
	f.speech.EXPECT().Render(mock.Anything, owner, "кіт", "voice:uk-mykyta").Return(usecase.Audio{Samples: make([]float32, 44100), Rate: 44100}, nil).Once()
	written := 0
	f.stream.EXPECT().Write(mock.Anything).Run(func(s []float32) { written += len(s) }).Return(nil)
	f.stream.EXPECT().Close().Return([]byte("ogg"), nil).Once()
	fileID := uuid.NewV7()
	f.files.EXPECT().Store(mock.Anything, owner, "Урок: Тварини", "audio/ogg", []byte("ogg")).Return(fileID, nil).Once()

	got := run(t, f, job)

	require.Equal(t, domain.StatusDone, got.Status)
	require.Equal(t, 100, got.Progress)
	require.Equal(t, &fileID, got.FileID)
	perPass := (2 + 0.5 + 1) + (2 + 0.5)
	want := 2*perPass + 3*1.0
	require.InDelta(t, want, float64(written)/usecase.Rate, 0.01)
	require.InDelta(t, want*1000, float64(got.DurationMs), 10)
}

func TestLessonFailsWhenLibraryIsFull(t *testing.T) {
	f := newFixture(t, defaultConfig())
	script, err := domain.Script{}.Normalize(100)
	require.NoError(t, err)
	job := domain.NewLesson(uuid.NewV7(), owner, deck, script, now)
	f.decks.EXPECT().Cards(mock.Anything, owner, deck, 100).Return(usecase.Deck{Name: "d", Cards: twoCards().Cards[:1]}, nil).Once()
	f.encoder.EXPECT().Stream(mock.Anything, usecase.Rate).Return(f.stream, nil).Once()
	f.speech.EXPECT().Render(mock.Anything, owner, mock.Anything, mock.Anything).Return(seconds(0.5), nil)
	f.stream.EXPECT().Write(mock.Anything).Return(nil)
	f.stream.EXPECT().Close().Return([]byte("ogg"), nil).Once()
	f.files.EXPECT().Store(mock.Anything, owner, mock.Anything, "audio/ogg", mock.Anything).Return(uuid.UUID{}, domain.ErrStorageFull).Once()
	f.stream.EXPECT().Abort().Maybe()

	got := run(t, f, job)

	require.Equal(t, domain.StatusFailed, got.Status)
	require.Contains(t, got.Error, "library is full")
}

func TestLessonStopsAtMaxDuration(t *testing.T) {
	cfg := defaultConfig()
	cfg.MaxDuration = time.Second
	f := newFixture(t, cfg)
	script, err := domain.Script{}.Normalize(100)
	require.NoError(t, err)
	job := domain.NewLesson(uuid.NewV7(), owner, deck, script, now)
	f.decks.EXPECT().Cards(mock.Anything, owner, deck, 100).Return(twoCards(), nil).Once()
	f.encoder.EXPECT().Stream(mock.Anything, usecase.Rate).Return(f.stream, nil).Once()
	f.speech.EXPECT().Render(mock.Anything, owner, "cat", "").Return(seconds(2), nil).Once()
	f.stream.EXPECT().Abort().Once()

	got := run(t, f, job)

	require.Equal(t, domain.StatusFailed, got.Status)
	require.Contains(t, got.Error, "too long")
}

func TestBundleSpeaksEverySideWithSubjects(t *testing.T) {
	f := newFixture(t, defaultConfig())
	bundle, err := domain.Bundle{Front: "voice:en-joe"}.Normalize()
	require.NoError(t, err)
	job := domain.NewBundle(uuid.NewV7(), owner, deck, bundle, now)
	cards := twoCards()
	f.decks.EXPECT().Cards(mock.Anything, owner, deck, 100).Return(cards, nil).Once()
	f.speech.EXPECT().Speak(mock.Anything, owner, "cat", "voice:en-joe", domain.SubjectOf(cards.Cards[0].ID, domain.Front)).Return(nil).Once()
	f.speech.EXPECT().Speak(mock.Anything, owner, "кіт", "voice:uk-mykyta", domain.SubjectOf(cards.Cards[0].ID, domain.Back)).Return(errors.Join(domain.ErrBusy)).Once()
	f.speech.EXPECT().Speak(mock.Anything, owner, "кіт", "voice:uk-mykyta", domain.SubjectOf(cards.Cards[0].ID, domain.Back)).Return(nil).Once()
	f.speech.EXPECT().Speak(mock.Anything, owner, "dog", "voice:en-joe", domain.SubjectOf(cards.Cards[1].ID, domain.Front)).Return(domain.ErrNothingToSay).Once()

	got := run(t, f, job)

	require.Equal(t, domain.StatusDone, got.Status)
	require.Equal(t, 2, got.Clips)
	require.Equal(t, "Тварини", got.Title)
}

func TestCreateLessonLimitsActiveJobs(t *testing.T) {
	f := newFixture(t, defaultConfig())
	f.repo.EXPECT().CountActive(mock.Anything, owner).Return(2, nil).Once()

	_, err := f.svc.CreateLesson(context.Background(), owner, deck, domain.Script{})

	require.ErrorIs(t, err, domain.ErrTooManyJobs)
}

func TestCreateLessonChecksDeckAndShuffles(t *testing.T) {
	f := newFixture(t, defaultConfig())
	f.repo.EXPECT().CountActive(mock.Anything, owner).Return(0, nil).Once()
	f.decks.EXPECT().Cards(mock.Anything, owner, deck, 1).Return(usecase.Deck{}, nil).Once()
	f.repo.EXPECT().Insert(mock.Anything, mock.MatchedBy(func(j domain.Job) bool {
		return j.Kind == domain.KindLesson && j.Script.Seed != 0 && j.Status == domain.StatusQueued
	})).Return(nil).Once()

	job, err := f.svc.CreateLesson(context.Background(), owner, deck, domain.Script{Order: domain.OrderShuffle})

	require.NoError(t, err)
	require.Equal(t, deck, job.DeckID)

	f.repo.EXPECT().CountActive(mock.Anything, owner).Return(0, nil).Once()
	f.decks.EXPECT().Cards(mock.Anything, owner, deck, 1).Return(usecase.Deck{}, domain.ErrDeckNotFound).Once()
	_, err = f.svc.CreateBundle(context.Background(), owner, deck, domain.Bundle{})
	require.ErrorIs(t, err, domain.ErrDeckNotFound)
}

func TestRemoveCancelsOrDeletes(t *testing.T) {
	f := newFixture(t, defaultConfig())
	id := uuid.NewV7()
	f.repo.EXPECT().Cancel(mock.Anything, owner, id, now).Return(true, nil).Once()
	require.NoError(t, f.svc.Remove(context.Background(), owner, id))

	f.repo.EXPECT().Cancel(mock.Anything, owner, id, now).Return(false, nil).Once()
	f.repo.EXPECT().Delete(mock.Anything, owner, id).Return(false, nil).Once()
	require.ErrorIs(t, f.svc.Remove(context.Background(), owner, id), domain.ErrNotFound)
}
