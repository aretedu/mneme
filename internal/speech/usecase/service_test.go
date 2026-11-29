package usecase_test

import (
	"context"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-audio/internal/speech/config"
	"github.com/aretedu/mneme-audio/internal/speech/domain"
	"github.com/aretedu/mneme-audio/internal/speech/usecase"
	"github.com/aretedu/mneme-audio/internal/speech/usecase/mocks"
)

var (
	owner = uuid.NewV7()
	now   = time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC)
	lada  = domain.Voice{ID: "uk-lada", Language: "uk", Model: "uk", Phonemes: domain.PhonemesText, SHA256: "a"}
	joe   = domain.Voice{ID: "en-joe", Language: "en", Model: "en", Phonemes: domain.PhonemesEspeak, EspeakVoice: "en-us", SHA256: "b"}
)

type fixture struct {
	svc        *usecase.Service
	engine     *mocks.MockEngine
	phonemizer *mocks.MockPhonemizer
	encoder    *mocks.MockEncoder
	repo       *mocks.MockRepository
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	f := fixture{
		engine:     mocks.NewMockEngine(t),
		phonemizer: mocks.NewMockPhonemizer(t),
		encoder:    mocks.NewMockEncoder(t),
		repo:       mocks.NewMockRepository(t),
	}
	cfg := config.Config{DatabaseURL: "x", ModelsDir: "m", Threads: 1, LoadedModels: 1, Concurrency: 1, QueueWait: 50 * time.Millisecond, MaxTextRunes: 100, MaxPreviewRunes: 20, MaxCharacters: 2, MaxBodyBytes: 1, EspeakPath: "e", FFmpegPath: "f", OpusBitrate: "24k"}
	f.svc = usecase.NewService(cfg, []domain.Voice{lada, joe}, f.engine, f.phonemizer, f.encoder, f.repo, func() time.Time { return now })
	return f
}

func ukrainianTokens(r rune) bool {
	return r == ' ' || r == ',' || r == '.' || r == '!' || r == '?' || r == '́' || (r >= 'а' && r <= 'я') || r == 'і' || r == 'ї' || r == 'є' || r == '\''
}

func audio(seconds float64) usecase.Audio {
	return usecase.Audio{Samples: make([]float32, int(seconds*22050)), Rate: 22050}
}

func TestRenderSplitsSentencesAndPauses(t *testing.T) {
	f := newFixture(t)
	f.engine.EXPECT().Tokens(lada).Return(ukrainianTokens, nil)
	var said []string
	f.engine.EXPECT().Generate(mock.Anything, lada, mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, _ domain.Voice, ph []rune, p domain.Params) (usecase.Audio, error) {
		said = append(said, string(ph))
		require.Equal(t, 1.0, p.Speed)
		return audio(1), nil
	}).Twice()

	got, err := f.svc.Render(context.Background(), owner, usecase.SpeechRequest{Text: "Привіт, світе! Друге речення [pause 0.2]"})

	require.NoError(t, err)
	require.Equal(t, []string{"привіт, світе!", "друге речення"}, said)
	require.Greater(t, got.Duration(), 2*time.Second)
	require.Less(t, got.Duration(), 2600*time.Millisecond)
}

func TestRenderEnglishThroughEspeakWithCharacter(t *testing.T) {
	f := newFixture(t)
	character := domain.Character{ID: uuid.NewV7(), OwnerID: owner, VoiceID: "en-joe", Params: domain.Params{Speed: 1.2, Pitch: 2, Pause: 0.1, Expressiveness: 1}}
	f.repo.EXPECT().GetCharacter(mock.Anything, owner, character.ID).Return(character, nil).Once()
	f.phonemizer.EXPECT().Phonemize(mock.Anything, "en-us", "Hello").Return("həlˈoʊ", nil).Once()
	f.phonemizer.EXPECT().Phonemize(mock.Anything, "en-us", "world").Return("wˈɜːld", nil).Once()
	f.engine.EXPECT().Generate(mock.Anything, joe, []rune("həlˈoʊ, wˈɜːld!"), domain.Params{Speed: 1.2, Pitch: 2, Pause: 0.1, Expressiveness: 1}).Return(audio(1), nil).Once()
	f.encoder.EXPECT().Shift(mock.Anything, mock.Anything, 2.0).Return(audio(1), nil).Once()

	_, err := f.svc.Render(context.Background(), owner, usecase.SpeechRequest{Text: "Hello, world!", Voice: domain.VoiceRef{CharacterID: &character.ID}})

	require.NoError(t, err)
}

func TestRenderRejects(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	_, err := f.svc.Render(ctx, owner, usecase.SpeechRequest{Text: strings.Repeat("а", 101)})
	require.ErrorIs(t, err, domain.ErrTooLong)
	_, err = f.svc.Render(ctx, owner, usecase.SpeechRequest{Text: "   "})
	require.ErrorIs(t, err, domain.ErrNothingToSay)
	_, err = f.svc.Render(ctx, owner, usecase.SpeechRequest{Text: "x", Voice: domain.VoiceRef{VoiceID: "nope"}})
	require.ErrorIs(t, err, domain.ErrVoiceMissing)
	fast := 9.0
	_, err = f.svc.Render(ctx, owner, usecase.SpeechRequest{Text: "x", Params: domain.ParamsPatch{Speed: &fast}})
	require.ErrorIs(t, err, domain.ErrInvalid)
	_, err = f.svc.Preview(ctx, owner, usecase.SpeechRequest{Text: strings.Repeat("а", 21)})
	require.ErrorIs(t, err, domain.ErrTooLong)
}

func TestPunctuationOnlyHasNothingToSay(t *testing.T) {
	f := newFixture(t)
	f.engine.EXPECT().Tokens(lada).Return(ukrainianTokens, nil).Maybe()

	_, err := f.svc.Preview(context.Background(), owner, usecase.SpeechRequest{Text: "🙂 [pause 1]", Voice: domain.VoiceRef{VoiceID: "uk-lada"}})

	require.ErrorIs(t, err, domain.ErrNothingToSay)
}

func TestBusyWhenAllSlotsAreTaken(t *testing.T) {
	f := newFixture(t)
	release := make(chan struct{})
	started := make(chan struct{})
	f.engine.EXPECT().Tokens(lada).Return(ukrainianTokens, nil)
	f.engine.EXPECT().Generate(mock.Anything, lada, mock.Anything, mock.Anything).RunAndReturn(func(context.Context, domain.Voice, []rune, domain.Params) (usecase.Audio, error) {
		close(started)
		<-release
		return audio(0.5), nil
	}).Once()
	f.encoder.EXPECT().Encode(mock.Anything, mock.Anything).Return([]byte("ogg"), nil).Once()
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = f.svc.Preview(context.Background(), owner, usecase.SpeechRequest{Text: "раз"})
	}()
	<-started

	_, err := f.svc.Preview(context.Background(), owner, usecase.SpeechRequest{Text: "два"})
	close(release)
	<-done

	require.ErrorIs(t, err, domain.ErrBusy)
}

func TestCharacters(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.repo.EXPECT().CountCharacters(mock.Anything, owner).Return(0, nil).Once()
	f.repo.EXPECT().InsertCharacter(mock.Anything, mock.MatchedBy(func(c domain.Character) bool {
		return c.Name == "Бабуся" && c.Params.Speed == 0.85
	})).Return(nil).Once()

	c, err := f.svc.CreateCharacter(ctx, owner, usecase.CharacterInput{Name: "  Бабуся ", VoiceID: "uk-tetiana-missing", Params: domain.DefaultParams()})
	require.ErrorIs(t, err, domain.ErrInvalid)

	params := domain.DefaultParams()
	params.Speed = 0.84
	c, err = f.svc.CreateCharacter(ctx, owner, usecase.CharacterInput{Name: "  Бабуся ", VoiceID: "uk-lada", Params: params})
	require.NoError(t, err)
	require.Equal(t, now, c.CreatedAt)

	f.repo.EXPECT().CountCharacters(mock.Anything, owner).Return(2, nil).Once()
	_, err = f.svc.CreateCharacter(ctx, owner, usecase.CharacterInput{Name: "Ще", VoiceID: "uk-lada", Params: domain.DefaultParams()})
	require.ErrorIs(t, err, domain.ErrInvalid)
}

func TestDefaultVoiceFollowsLanguage(t *testing.T) {
	f := newFixture(t)

	require.Equal(t, "uk-lada", f.svc.DefaultVoice("uk"))
	require.Equal(t, "en-joe", f.svc.DefaultVoice("en"))
	require.Equal(t, "uk-lada", f.svc.DefaultVoice("fr"))
}

func TestResample(t *testing.T) {
	in := usecase.Audio{Samples: make([]float32, 22050), Rate: 22050}

	out := usecase.Resample(in, 44100)

	require.Equal(t, 44100, out.Rate)
	require.Len(t, out.Samples, 44100)
}

func TestCopyCharacterKeepsFirstAuthor(t *testing.T) {
	f := newFixture(t)
	author, middle := uuid.NewV7(), uuid.NewV7()
	published := now
	source := domain.Character{ID: uuid.NewV7(), OwnerID: middle, Name: "Бабуся", VoiceID: "uk-lada", Params: domain.DefaultParams(), PublishedAt: &published, Origin: &domain.CharacterOrigin{CharacterID: uuid.NewV7(), AuthorID: author}}
	f.repo.EXPECT().GetPublic(mock.Anything, source.ID).Return(source, nil).Twice()
	f.repo.EXPECT().CountCharacters(mock.Anything, owner).Return(0, nil).Once()
	f.repo.EXPECT().InsertCharacter(mock.Anything, mock.MatchedBy(func(c domain.Character) bool {
		return c.OwnerID == owner && c.Origin.AuthorID == author && c.Origin.CharacterID == source.ID && !c.Public()
	})).Return(nil).Once()
	f.repo.EXPECT().IncrementCopies(mock.Anything, source.ID).Return(nil).Once()

	copied, err := f.svc.CopyCharacter(context.Background(), owner, source.ID)
	require.NoError(t, err)
	require.Equal(t, "Бабуся", copied.Name)

	_, err = f.svc.CopyCharacter(context.Background(), middle, source.ID)
	require.ErrorIs(t, err, domain.ErrInvalid)
}
