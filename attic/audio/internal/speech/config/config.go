package config

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type Config struct {
	DatabaseURL     string        `env:"DATABASE_URL,required,notEmpty"`
	ModelsDir       string        `env:"MODELS_DIR" envDefault:"/models"`
	Threads         int           `env:"THREADS" envDefault:"2"`
	LoadedModels    int           `env:"LOADED_MODELS" envDefault:"4"`
	Concurrency     int           `env:"CONCURRENCY" envDefault:"2"`
	QueueWait       time.Duration `env:"QUEUE_WAIT" envDefault:"10s"`
	IdleUnload      time.Duration `env:"IDLE_UNLOAD" envDefault:"5m"`
	MaxTextRunes    int           `env:"MAX_TEXT_RUNES" envDefault:"2000"`
	MaxPreviewRunes int           `env:"MAX_PREVIEW_RUNES" envDefault:"300"`
	MaxCharacters   int           `env:"MAX_CHARACTERS" envDefault:"50"`
	MaxBodyBytes    int64         `env:"MAX_BODY_BYTES" envDefault:"65536"`
	EspeakPath      string        `env:"ESPEAK_PATH" envDefault:"espeak-ng"`
	FFmpegPath      string        `env:"FFMPEG_PATH" envDefault:"ffmpeg"`
	OpusBitrate     string        `env:"OPUS_BITRATE" envDefault:"24k"`
	CacheBytes      int64         `env:"CACHE_BYTES" envDefault:"134217728"`
	CacheTTL        time.Duration `env:"CACHE_TTL" envDefault:"720h"`
}

func (c Config) Validate() error {
	var errs []error
	if strings.TrimSpace(c.DatabaseURL) == "" {
		errs = append(errs, errors.New("database url is required"))
	}

	if strings.TrimSpace(c.ModelsDir) == "" {
		errs = append(errs, errors.New("models dir is required"))
	}

	if c.Threads <= 0 || c.LoadedModels <= 0 || c.Concurrency <= 0 {
		errs = append(errs, errors.New("threads, loaded models and concurrency must be positive"))
	}

	if c.QueueWait <= 0 {
		errs = append(errs, errors.New("queue wait must be positive"))
	}

	if c.IdleUnload < 0 {
		errs = append(errs, errors.New("idle unload must not be negative"))
	}

	if c.MaxTextRunes <= 0 || c.MaxPreviewRunes <= 0 || c.MaxCharacters <= 0 || c.MaxBodyBytes <= 0 {
		errs = append(errs, errors.New("limits must be positive"))
	}

	if c.CacheBytes < 0 || c.CacheTTL <= 0 {
		errs = append(errs, errors.New("cache bytes must not be negative and cache ttl must be positive"))
	}

	if c.EspeakPath == "" || c.FFmpegPath == "" || c.OpusBitrate == "" {
		errs = append(errs, errors.New("espeak path, ffmpeg path and opus bitrate are required"))
	}

	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("speech config: %w", err)
	}

	return nil
}
