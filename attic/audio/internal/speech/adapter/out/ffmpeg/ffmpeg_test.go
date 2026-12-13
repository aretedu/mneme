package ffmpeg_test

import (
	"bytes"
	"context"
	"math"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-audio/internal/speech/adapter/out/ffmpeg"
	"github.com/aretedu/mneme-audio/internal/speech/usecase"
)

func tone(seconds float64) usecase.Audio {
	rate := 22050

	samples := make([]float32, int(seconds*float64(rate)))
	for i := range samples {
		samples[i] = float32(0.3 * math.Sin(2*math.Pi*220*float64(i)/float64(rate)))
	}

	return usecase.Audio{Samples: samples, Rate: rate}
}

func codec(t *testing.T) ffmpeg.Codec {
	t.Helper()

	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg is not installed")
	}

	return ffmpeg.New("ffmpeg", "24k")
}

func TestEncodeProducesOggOpus(t *testing.T) {
	data, err := codec(t).Encode(context.Background(), tone(1))

	require.NoError(t, err)
	require.True(t, bytes.HasPrefix(data, []byte("OggS")))
	require.Contains(t, string(data[:200]), "OpusHead")
	require.Less(t, len(data), 10_000)
}

func TestShiftKeepsDuration(t *testing.T) {
	in := tone(1)

	out, err := codec(t).Shift(context.Background(), in, 3)

	require.NoError(t, err)
	require.Equal(t, in.Rate, out.Rate)
	require.InDelta(t, len(in.Samples), len(out.Samples), float64(in.Rate)/20)
}

func TestStream(t *testing.T) {
	s, err := codec(t).Stream(context.Background(), 22050)
	require.NoError(t, err)

	for range 3 {
		require.NoError(t, s.Write(tone(0.5).Samples))
	}

	data, err := s.Close()

	require.NoError(t, err)
	require.True(t, bytes.HasPrefix(data, []byte("OggS")))
}

func TestStreamAbort(t *testing.T) {
	s, err := codec(t).Stream(context.Background(), 22050)
	require.NoError(t, err)
	require.NoError(t, s.Write(tone(0.1).Samples))

	s.Abort()
	_, err = s.Close()

	require.NoError(t, err)
}
