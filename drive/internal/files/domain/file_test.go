package domain_test

import (
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-drive/internal/files/domain"
)

var (
	now      = time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC)
	services = map[string]bool{"cards": true}
)

func header() domain.Header {
	return domain.Header{OwnerID: uuid.NewV7(), Service: "cards", Name: "  Photo\tof\n a cat ", ContentType: "image/JPEG", Size: 10}
}

func TestNewFile(t *testing.T) {
	id := uuid.NewV7()
	h := header()

	file, err := domain.NewFile(id, h, services, 100, now)

	require.NoError(t, err)
	require.Equal(t, "Photo of a cat", file.Name)
	require.Equal(t, "image/jpeg", file.ContentType)
	require.Equal(t, h.OwnerID.String()+"/"+id.String(), file.ObjectKey)
}

func TestNewFileRejects(t *testing.T) {
	tests := map[string]func(*domain.Header){
		"no owner":       func(h *domain.Header) { h.OwnerID = uuid.Nil() },
		"service":        func(h *domain.Header) { h.Service = "audio" },
		"html":           func(h *domain.Header) { h.ContentType = "text/html" },
		"svg":            func(h *domain.Header) { h.ContentType = "image/svg+xml" },
		"broken type":    func(h *domain.Header) { h.ContentType = "image/" },
		"empty":          func(h *domain.Header) { h.Size = 0 },
		"over the limit": func(h *domain.Header) { h.Size = 101 },
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			h := header()
			mutate(&h)

			_, err := domain.NewFile(uuid.NewV7(), h, services, 100, now)

			require.ErrorIs(t, err, domain.ErrInvalid)
		})
	}
}

func TestCleanName(t *testing.T) {
	require.Equal(t, "file", domain.CleanName(" \t\u200b"))
	require.Equal(t, "ab", domain.CleanName("a\x00b"))
	require.Equal(t, "a b", domain.CleanName("a\u202e  b"))
	require.Equal(t, domain.MaxNameRunes, len([]rune(domain.CleanName(strings.Repeat("я", 500)))))
	require.Equal(t, "ok", domain.CleanName("o\xffk"))
}

func TestValidService(t *testing.T) {
	require.True(t, domain.ValidService("cards"))
	require.True(t, domain.ValidService("audio-2"))
	require.False(t, domain.ValidService(""))
	require.False(t, domain.ValidService("Cards"))
	require.False(t, domain.ValidService("a/b"))
	require.False(t, domain.ValidService(strings.Repeat("a", 33)))
}

func TestCopied(t *testing.T) {
	h := header()
	file, err := domain.NewFile(uuid.NewV7(), h, services, 100, now)
	require.NoError(t, err)
	owner, id := uuid.NewV7(), uuid.NewV7()

	copied := file.Copied(id, owner, "", now)

	require.Equal(t, file.Name, copied.Name)
	require.Equal(t, owner, copied.OwnerID)
	require.Equal(t, owner.String()+"/"+id.String(), copied.ObjectKey)
	require.Equal(t, file.Size, copied.Size)
}

func TestQuotaError(t *testing.T) {
	err := &domain.QuotaError{Used: 90, Quota: 100, Need: 20}
	require.ErrorIs(t, err, domain.ErrQuotaExceeded)
	require.Equal(t, int64(10), domain.Usage{UsedBytes: 90, QuotaBytes: 100}.FreeBytes())
	require.Equal(t, int64(0), domain.Usage{UsedBytes: 120, QuotaBytes: 100}.FreeBytes())
}
