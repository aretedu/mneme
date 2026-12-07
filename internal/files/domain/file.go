package domain

import (
	"errors"
	"fmt"
	"mime"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
	"uuid"
)

const (
	MaxNameRunes    = 200
	maxServiceBytes = 32
	fallbackName    = "file"
)

var (
	ErrNotFound      = errors.New("file not found")
	ErrInvalid       = errors.New("invalid file")
	ErrQuotaExceeded = errors.New("storage quota exceeded")
)

var contentTypes = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
	"audio/wav":  true,
	"audio/mpeg": true,
	"audio/ogg":  true,
	"audio/webm": true,
	"audio/opus": true,
	"audio/flac": true,
}

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

func (e *ValidationError) Is(target error) bool {
	return target == ErrInvalid
}

type QuotaError struct {
	Used  int64
	Quota int64
	Need  int64
}

func (e *QuotaError) Error() string {
	return fmt.Sprintf("storage quota exceeded: %d of %d bytes used, %d more needed", e.Used, e.Quota, e.Need)
}

func (e *QuotaError) Is(target error) bool {
	return target == ErrQuotaExceeded
}

type File struct {
	ID          uuid.UUID
	OwnerID     uuid.UUID
	Service     string
	Name        string
	ContentType string
	Size        int64
	ObjectKey   string
	CreatedAt   time.Time
}

type Usage struct {
	UsedBytes  int64
	QuotaBytes int64
	Files      int64
}

func (u Usage) FreeBytes() int64 {
	return max(0, u.QuotaBytes-u.UsedBytes)
}

type Header struct {
	OwnerID     uuid.UUID
	Service     string
	Name        string
	ContentType string
	Size        int64
}

func ObjectKey(ownerID, fileID uuid.UUID) string {
	return ownerID.String() + "/" + fileID.String()
}

func NewFile(id uuid.UUID, h Header, services map[string]bool, maxBytes int64, now time.Time) (File, error) {
	var problems []string
	if h.OwnerID == uuid.Nil() {
		problems = append(problems, "owner is required")
	}

	if !services[h.Service] {
		problems = append(problems, fmt.Sprintf("service %q may not store files", h.Service))
	}

	contentType, err := NormalizeContentType(h.ContentType)
	if err != nil {
		problems = append(problems, err.Error())
	}

	switch {
	case h.Size <= 0:
		problems = append(problems, "size must be positive")
	case h.Size > maxBytes:
		problems = append(problems, fmt.Sprintf("file is larger than %d bytes", maxBytes))
	}

	if len(problems) > 0 {
		return File{}, &ValidationError{Message: strings.Join(problems, "; ")}
	}

	return File{
		ID:          id,
		OwnerID:     h.OwnerID,
		Service:     h.Service,
		Name:        CleanName(h.Name),
		ContentType: contentType,
		Size:        h.Size,
		ObjectKey:   ObjectKey(h.OwnerID, id),
		CreatedAt:   now,
	}, nil
}

func (f File) Copied(id, owner uuid.UUID, name string, now time.Time) File {
	if strings.TrimSpace(name) == "" {
		name = f.Name
	}

	return File{
		ID:          id,
		OwnerID:     owner,
		Service:     f.Service,
		Name:        CleanName(name),
		ContentType: f.ContentType,
		Size:        f.Size,
		ObjectKey:   ObjectKey(owner, id),
		CreatedAt:   now,
	}
}

func NormalizeContentType(raw string) (string, error) {
	mediaType, _, err := mime.ParseMediaType(raw)
	if err != nil || !contentTypes[strings.ToLower(mediaType)] {
		return "", fmt.Errorf("content type %q is not allowed", raw)
	}

	return strings.ToLower(mediaType), nil
}

func ValidService(name string) bool {
	if name == "" || len(name) > maxServiceBytes {
		return false
	}

	for _, r := range name {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-') {
			return false
		}
	}

	return true
}

func CleanName(raw string) string {
	if !utf8.ValidString(raw) {
		raw = strings.ToValidUTF8(raw, "")
	}

	var b strings.Builder
	runes := 0
	space := false

	for _, r := range raw {
		if runes >= MaxNameRunes {
			break
		}

		switch {
		case unicode.IsSpace(r):
			space = b.Len() > 0
			continue
		case unicode.IsControl(r) || unicode.Is(unicode.Cf, r):
			continue
		}

		if space {
			b.WriteByte(' ')
			runes++
			space = false

			if runes >= MaxNameRunes {
				break
			}
		}

		b.WriteRune(r)
		runes++
	}

	if b.Len() == 0 {
		return fallbackName
	}

	return b.String()
}
