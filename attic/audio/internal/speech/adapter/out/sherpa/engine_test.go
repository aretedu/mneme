package sherpa_test

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-audio/internal/speech/adapter/out/espeak"
	"github.com/aretedu/mneme-audio/internal/speech/adapter/out/sherpa"
	"github.com/aretedu/mneme-audio/internal/speech/catalog"
	"github.com/aretedu/mneme-audio/internal/speech/domain"
)

func voices(t *testing.T) (string, map[string]domain.Voice) {
	t.Helper()

	dir := os.Getenv("MNEME_AUDIO_TEST_MODELS")
	if dir == "" {
		t.Skip("MNEME_AUDIO_TEST_MODELS is not set")
	}

	all, err := catalog.Voices()
	require.NoError(t, err)
	installed, _ := catalog.Installed(all, dir)

	byID := map[string]domain.Voice{}
	for _, v := range installed {
		byID[v.ID] = v
	}

	return dir, byID
}

func TestGenerateUkrainianSpeakers(t *testing.T) {
	dir, byID := voices(t)
	engine := sherpa.New(sherpa.Config{ModelsDir: dir, Threads: 2, MaxLoaded: 2})
	t.Cleanup(engine.Close)

	for _, id := range []string{"uk-lada", "uk-mykyta", "uk-tetiana"} {
		voice, ok := byID[id]
		if !ok {
			t.Skipf("%s is not installed", id)
		}

		allowed, err := engine.Tokens(voice)
		require.NoError(t, err)
		require.True(t, allowed('ї'))
		require.True(t, allowed('́'))
		require.False(t, allowed('x'))

		audio, err := engine.Generate(context.Background(), voice, []rune("приві́т, як спра́ви?"), domain.DefaultParams())

		require.NoError(t, err)
		require.Equal(t, 22050, audio.Rate)
		require.Greater(t, audio.Duration().Seconds(), 0.5)
		require.Less(t, audio.Duration().Seconds(), 5.0)
	}
}

func TestGenerateEnglishWithEspeak(t *testing.T) {
	dir, byID := voices(t)

	voice, ok := byID["en-kristin"]
	if !ok {
		t.Skip("en-kristin is not installed")
	}

	ph, err := espeak.New("espeak-ng").Phonemize(context.Background(), voice.EspeakVoice, "Hello world")
	if err != nil {
		t.Skipf("espeak-ng: %v", err)
	}

	engine := sherpa.New(sherpa.Config{ModelsDir: dir, Threads: 2, MaxLoaded: 1})
	t.Cleanup(engine.Close)

	audio, err := engine.Generate(context.Background(), voice, []rune(ph+"."), domain.DefaultParams())

	require.NoError(t, err)
	require.Greater(t, audio.Duration().Seconds(), 0.4)
}

func TestSpeedAndEvictionUnderConcurrency(t *testing.T) {
	dir, byID := voices(t)

	voice, ok := byID["uk-lada"]
	if !ok {
		t.Skip("uk-lada is not installed")
	}

	engine := sherpa.New(sherpa.Config{ModelsDir: dir, Threads: 1, MaxLoaded: 1})
	t.Cleanup(engine.Close)
	phonemes := []rune("це довге речення для перевірки швидкості мовлення.")

	slow, err := engine.Generate(context.Background(), voice, phonemes, domain.Params{Speed: 0.7, Expressiveness: 0.5})
	require.NoError(t, err)
	fast, err := engine.Generate(context.Background(), voice, phonemes, domain.Params{Speed: 1.5, Expressiveness: 0.5})
	require.NoError(t, err)
	require.Greater(t, slow.Duration(), fast.Duration())

	var wg sync.WaitGroup
	errs := make(chan error, 6)

	for i := range 6 {
		wg.Go(func() {
			_, err := engine.Generate(context.Background(), voice, phonemes, domain.Params{Speed: 1, Expressiveness: float64(i%3) / 2})
			errs <- err
		})
	}

	wg.Wait()
	close(errs)

	for err := range errs {
		require.NoError(t, err)
	}
}

func TestUnloadIdleFreesModelsAndReloadsOnDemand(t *testing.T) {
	dir, byID := voices(t)

	voice, ok := byID["uk-lada"]
	if !ok {
		t.Skip("uk-lada is not installed")
	}

	engine := sherpa.New(sherpa.Config{ModelsDir: dir, Threads: 2, MaxLoaded: 2, IdleUnload: time.Minute})
	t.Cleanup(engine.Close)
	phonemes := []rune("приві́т.")

	require.Equal(t, 0, engine.Loaded())
	_, err := engine.Generate(context.Background(), voice, phonemes, domain.DefaultParams())
	require.NoError(t, err)
	require.Equal(t, 1, engine.Loaded())

	require.Equal(t, 0, engine.UnloadIdle(time.Now().Add(30*time.Second)))
	require.Equal(t, 1, engine.Loaded())

	require.Equal(t, 1, engine.UnloadIdle(time.Now().Add(2*time.Minute)))
	require.Equal(t, 0, engine.Loaded())

	audio, err := engine.Generate(context.Background(), voice, phonemes, domain.DefaultParams())
	require.NoError(t, err)
	require.NotEmpty(t, audio.Samples)
	require.Equal(t, 1, engine.Loaded())
}
