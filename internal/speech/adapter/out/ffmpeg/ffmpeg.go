package ffmpeg

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/aretedu/mneme-audio/internal/speech/usecase"
)

const (
	outputRate = 48000
	clipLimit  = 2 * time.Minute
)

type Codec struct {
	path    string
	bitrate string
}

var _ usecase.Encoder = Codec{}

func New(path, bitrate string) Codec {
	return Codec{path: path, bitrate: bitrate}
}

func (c Codec) Encode(ctx context.Context, audio usecase.Audio) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, clipLimit)
	defer cancel()

	return c.run(ctx, c.encodeArgs(audio.Rate), pcm(audio.Samples))
}

func (c Codec) Shift(ctx context.Context, audio usecase.Audio, semitones float64) (usecase.Audio, error) {
	if semitones == 0 || len(audio.Samples) == 0 {
		return audio, nil
	}

	ctx, cancel := context.WithTimeout(ctx, clipLimit)
	defer cancel()
	factor := math.Pow(2, semitones/12)
	rate := strconv.Itoa(audio.Rate)
	filter := fmt.Sprintf("asetrate=%d,aresample=%s:resampler=soxr,atempo=%s",
		int(math.Round(float64(audio.Rate)*factor)), rate, strconv.FormatFloat(1/factor, 'f', 6, 64))

	out, err := c.run(ctx, []string{
		"-hide_banner", "-loglevel", "error", "-nostdin",
		"-f", "f32le", "-ar", rate, "-ac", "1", "-i", "pipe:0",
		"-af", filter,
		"-f", "f32le", "-ar", rate, "-ac", "1", "pipe:1",
	}, pcm(audio.Samples))
	if err != nil {
		return usecase.Audio{}, err
	}

	samples := make([]float32, len(out)/4)
	for i := range samples {
		samples[i] = math.Float32frombits(binary.LittleEndian.Uint32(out[i*4:]))
	}

	return usecase.Audio{Samples: samples, Rate: audio.Rate}, nil
}

func (c Codec) Stream(ctx context.Context, rate int) (usecase.Stream, error) {
	ctx, cancel := context.WithCancel(ctx)
	cmd := exec.CommandContext(ctx, c.path, c.encodeArgs(rate)...)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		cancel()
		return nil, err
	}

	s := &stream{cmd: cmd, stdin: stdin, cancel: cancel}

	cmd.Stdout, cmd.Stderr = &s.out, &s.errs
	if err := cmd.Start(); err != nil {
		cancel()
		return nil, fmt.Errorf("start ffmpeg: %w", err)
	}

	return s, nil
}

func (c Codec) encodeArgs(rate int) []string {
	return []string{
		"-hide_banner", "-loglevel", "error", "-nostdin",
		"-f", "f32le", "-ar", strconv.Itoa(rate), "-ac", "1", "-i", "pipe:0",
		"-af", "aresample=" + strconv.Itoa(outputRate) + ":resampler=soxr",
		"-c:a", "libopus", "-b:a", c.bitrate, "-application", "voip", "-frame_duration", "40",
		"-map_metadata", "-1",
		"-f", "ogg", "pipe:1",
	}
}

func (c Codec) run(ctx context.Context, args []string, input []byte) ([]byte, error) {
	cmd := exec.CommandContext(ctx, c.path, args...)
	cmd.Stdin = bytes.NewReader(input)

	var stdout, stderr bytes.Buffer

	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("ffmpeg: %w: %s", err, strings.TrimSpace(stderr.String()))
	}

	return stdout.Bytes(), nil
}

type stream struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	cancel context.CancelFunc
	out    bytes.Buffer
	errs   bytes.Buffer
	once   sync.Once
}

func (s *stream) Write(samples []float32) error {
	if _, err := s.stdin.Write(pcm(samples)); err != nil {
		return fmt.Errorf("write to ffmpeg: %w: %s", err, strings.TrimSpace(s.errs.String()))
	}

	return nil
}

func (s *stream) Close() ([]byte, error) {
	var err error
	s.once.Do(func() {
		defer s.cancel()

		if closeErr := s.stdin.Close(); closeErr != nil {
			err = closeErr
		}

		if waitErr := s.cmd.Wait(); waitErr != nil {
			err = errors.Join(err, fmt.Errorf("ffmpeg: %w: %s", waitErr, strings.TrimSpace(s.errs.String())))
		}
	})

	if err != nil {
		return nil, err
	}

	return s.out.Bytes(), nil
}

func (s *stream) Abort() {
	s.once.Do(func() {
		s.cancel()
		_ = s.stdin.Close()
		_ = s.cmd.Wait()
	})
}

func pcm(samples []float32) []byte {
	out := make([]byte, len(samples)*4)
	for i, v := range samples {
		binary.LittleEndian.PutUint32(out[i*4:], math.Float32bits(v))
	}

	return out
}
