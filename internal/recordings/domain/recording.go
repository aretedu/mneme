package domain

import (
	"bytes"
	"errors"
	"mime"
	"strings"
	"time"
	"uuid"
)

var (
	ErrNotFound     = errors.New("recording not found")
	ErrPoemNotFound = errors.New("poem not found")
	ErrInvalid      = errors.New("invalid recording")
	ErrStorageFull  = errors.New("your library is full: delete files you no longer need to free up space")
)

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

func (e *ValidationError) Is(target error) bool {
	return target == ErrInvalid
}

const (
	MaxPerPoem    = 50
	MaxDurationMs = 30 * 60 * 1000
)

type Recording struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	PoemID      uuid.UUID
	StanzaKey   *string
	FileID      uuid.UUID
	ContentType string
	Size        int64
	DurationMs  int
	CreatedAt   time.Time
}

func ContentType(header string, data []byte) (string, string, error) {
	media, _, err := mime.ParseMediaType(header)
	if err != nil {
		return "", "", &ValidationError{Message: "the recording must be audio/webm or audio/ogg"}
	}

	media = strings.ToLower(media)
	switch {
	case media == "audio/webm" && bytes.HasPrefix(data, []byte{0x1a, 0x45, 0xdf, 0xa3}):
		return media, "webm", nil
	case media == "audio/ogg" && bytes.HasPrefix(data, []byte("OggS")):
		return media, "ogg", nil
	}

	return "", "", &ValidationError{Message: "the recording must be audio/webm or audio/ogg"}
}

func ValidDuration(ms int) error {
	if ms < 0 || ms > MaxDurationMs {
		return &ValidationError{Message: "a recording can be at most 30 minutes long"}
	}

	return nil
}
