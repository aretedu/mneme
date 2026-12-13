package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"
	"unicode"
	"uuid"
)

const maxReturnToLength = 2048

type Session struct {
	TokenHash  []byte
	UserID     uuid.UUID
	CreatedAt  time.Time
	ExpiresAt  time.Time
	LastSeenAt time.Time
}

type LoginAttempt struct {
	State     string
	Nonce     string
	Verifier  string
	ReturnTo  string
	ExpiresAt time.Time
}

const sessionIDBytes = 8

func SessionID(tokenHash []byte) string {
	if len(tokenHash) < sessionIDBytes {
		return ""
	}

	return hex.EncodeToString(tokenHash[:sessionIDBytes])
}

func ParseSessionID(id string) ([]byte, error) {
	prefix, err := hex.DecodeString(id)
	if err != nil || len(prefix) != sessionIDBytes {
		return nil, ErrNotFound
	}

	return prefix, nil
}

func HashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func (s Session) Active(now time.Time) bool {
	return now.Before(s.ExpiresAt)
}

func (s Session) NeedsRenewal(now time.Time, renewAfter time.Duration) bool {
	return now.Sub(s.LastSeenAt) >= renewAfter
}

func (a LoginAttempt) Active(now time.Time) bool {
	return now.Before(a.ExpiresAt)
}

func SafeReturnTo(raw string) string {
	if raw == "" || len(raw) > maxReturnToLength || !strings.HasPrefix(raw, "/") {
		return "/"
	}

	if strings.HasPrefix(raw, "//") || strings.HasPrefix(raw, "/\\") {
		return "/"
	}

	for _, r := range raw {
		if unicode.IsControl(r) || r == '\\' {
			return "/"
		}
	}

	return raw
}
