package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"time"
	"uuid"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/aretedu/mneme-audio/internal/speech/domain"
	"github.com/aretedu/mneme-audio/internal/speech/sound"
	"github.com/aretedu/mneme-kit/telemetry"
)

const (
	ChunkVersion = 1
	segmentGap   = 0.12
	trimDB       = -45.0
	leadPad      = 0.05
	tailPad      = 0.08
	fadeSeconds  = 0.005
	expireEvery  = time.Hour
)

var chunkCount = telemetry.Counter(
	instrumentation, "mneme.audio.chunks", "{chunk}", "Speech chunks rendered, by cache result",
)

type synthesis struct {
	service *Service
	owner   uuid.UUID
	params  domain.Params
	wait    time.Duration
	release func()
}

func (c *synthesis) done() {
	if c.release != nil {
		c.release()
		c.release = nil
	}
}

func (c *synthesis) chunk(ctx context.Context, voice domain.Voice, speakable string) (Audio, error) {
	if speakable == "" {
		return Audio{}, nil
	}

	s := c.service
	key := ChunkKey(voice, c.params, speakable)

	cached := s.cfg.CacheBytes > 0
	if cached {
		audio, ok, err := s.repo.GetChunk(ctx, c.owner, key, s.now())
		switch {
		case err != nil:
			slog.WarnContext(ctx, "read speech chunk failed", "err", err)
		case ok:
			chunkCount.Add(ctx, 1, metric.WithAttributes(attribute.String("mneme.result", "hit")))
			return audio, nil
		}
	}

	phonemes, err := s.phonemes(ctx, voice, speakable)
	if err != nil || len(phonemes) == 0 {
		return Audio{}, err
	}

	if c.release == nil {
		release, err := s.acquire(ctx, c.wait)
		if err != nil {
			return Audio{}, err
		}

		c.release = release
	}

	raw, err := s.engine.Generate(ctx, voice, phonemes, c.params)
	if err != nil {
		return Audio{}, fmt.Errorf("generate speech: %w", err)
	}

	audio := Polish(raw)
	chunkCount.Add(ctx, 1, metric.WithAttributes(attribute.String("mneme.result", "miss")))

	if cached && len(audio.Samples) > 0 {
		if err := s.repo.PutChunk(ctx, c.owner, key, audio, s.now(), s.cfg.CacheBytes); err != nil {
			slog.WarnContext(ctx, "save speech chunk failed", "err", err)
		}

		s.expireChunks(ctx)
	}

	return audio, nil
}

func Polish(a Audio) Audio {
	samples := append([]float32(nil), sound.Trim(a.Samples, a.Rate, trimDB, leadPad, tailPad)...)
	sound.Normalize(samples, a.Rate)
	sound.Fade(samples, a.Rate, fadeSeconds)

	return Audio{Samples: samples, Rate: a.Rate}
}

func ChunkKey(voice domain.Voice, params domain.Params, speakable string) string {
	h := sha256.New()
	fmt.Fprintf(h, "%d\x00%s\x00%s\x00%d\x00%.3f\x00%.3f\x00%s",
		ChunkVersion, voice.ID, voice.SHA256, voice.Speaker, params.Speed, params.NoiseScale(), speakable)

	return hex.EncodeToString(h.Sum(nil))
}

func (s *Service) expireChunks(ctx context.Context) {
	now := s.now()

	last := s.expired.Load()
	if now.Unix()-last < int64(expireEvery/time.Second) || !s.expired.CompareAndSwap(last, now.Unix()) {
		return
	}

	n, err := s.repo.ExpireChunks(ctx, now.Add(-s.cfg.CacheTTL))
	if err != nil {
		slog.WarnContext(ctx, "expire speech chunks failed", "err", err)
		return
	}

	if n > 0 {
		slog.InfoContext(ctx, "speech chunks expired", "chunks", n)
	}
}
