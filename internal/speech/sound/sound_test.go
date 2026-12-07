package sound_test

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-audio/internal/speech/sound"
)

func sine(rate int, seconds, freq, amplitude float64) []float32 {
	out := make([]float32, int(seconds*float64(rate)))
	for i := range out {
		out[i] = float32(amplitude * math.Sin(2*math.Pi*freq*float64(i)/float64(rate)))
	}

	return out
}

func TestLoudnessMatchesReferenceSine(t *testing.T) {
	for _, rate := range []int{22050, 24000, 48000} {
		require.InDelta(t, -3.01, sound.Loudness(sine(rate, 2, 997, 1), rate), 0.15, "rate %d", rate)
		require.InDelta(t, -23.01, sound.Loudness(sine(rate, 2, 997, 0.1), rate), 0.15, "rate %d", rate)
	}
}

func TestLoudnessIgnoresSilenceAndShortInput(t *testing.T) {
	rate := 22050
	tone := sine(rate, 5, 997, 0.1)
	padded := append(append(make([]float32, rate*2), tone...), make([]float32, rate*2)...)
	require.InDelta(t, sound.Loudness(tone, rate), sound.Loudness(padded, rate), 0.5)
	require.InDelta(t, -23.01, sound.Loudness(sine(rate, 0.2, 997, 0.1), rate), 0.5)
	require.True(t, math.IsInf(sound.Loudness(make([]float32, rate), rate), -1))
	require.True(t, math.IsInf(sound.Loudness(nil, rate), -1))
}

func TestNormalizeBringsVoicesToOneLevel(t *testing.T) {
	rate := 22050
	r := rand.New(rand.NewPCG(1, 2))
	noise := func(amplitude float64) []float32 {
		out := make([]float32, rate)
		for i := range out {
			out[i] = float32(amplitude * (r.Float64()*2 - 1) * 0.3)
		}

		return out
	}
	quiet, loud := noise(0.1), noise(0.8)
	sound.Normalize(quiet, rate)
	sound.Normalize(loud, rate)
	require.InDelta(t, sound.TargetLUFS, sound.Loudness(quiet, rate), 0.1)
	require.InDelta(t, sound.TargetLUFS, sound.Loudness(loud, rate), 0.1)
}

func TestNormalizeKeepsPeaksUnderCeiling(t *testing.T) {
	rate := 22050
	spiky := sine(rate, 1, 997, 0.01)
	spiky[rate/2] = 0.5
	sound.Normalize(spiky, rate)
	require.LessOrEqual(t, 20*math.Log10(sound.Peak(spiky)), sound.CeilingDBFS+1e-6)

	silent := make([]float32, rate)
	sound.Normalize(silent, rate)
	require.Zero(t, sound.Peak(silent))
}

func TestTrimKeepsPadsAroundSpeech(t *testing.T) {
	rate := 1000

	samples := make([]float32, 1000)
	for i := 300; i < 600; i++ {
		samples[i] = 0.5
	}

	samples[10] = 0.0001
	trimmed := sound.Trim(samples, rate, -40, 0.05, 0.1)
	require.Len(t, trimmed, 50+300+100)
	require.Empty(t, sound.Trim(make([]float32, 100), rate, -40, 0.05, 0.1))
}

func TestFadeRampsEdges(t *testing.T) {
	samples := []float32{1, 1, 1, 1, 1, 1, 1, 1, 1, 1}
	sound.Fade(samples, 1000, 0.004)
	require.Equal(t, []float32{0, 0.25, 0.5, 0.75, 1, 1, 0.75, 0.5, 0.25, 0}, samples)
}
