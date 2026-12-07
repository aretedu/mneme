package domain

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
	"uuid"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrUnauthorized = errors.New("the access token is missing, expired or revoked")
	ErrTooMany      = errors.New("too many access tokens; delete one you no longer use")
)

type Scope string

const (
	ScopeRead  Scope = "read"
	ScopeWrite Scope = "write"
)

const (
	OAuthRead  = "decks:read"
	OAuthWrite = "decks:write"
)

func ParseScope(raw string) (Scope, error) {
	switch Scope(raw) {
	case ScopeRead, ScopeWrite:
		return Scope(raw), nil
	}

	return "", &ValidationError{Message: "scope must be read or write"}
}

func ScopeFromOAuth(raw string) Scope {
	fields := strings.Fields(raw)
	if slices.Contains(fields, OAuthWrite) {
		return ScopeWrite
	}

	if slices.Contains(fields, OAuthRead) {
		return ScopeRead
	}

	return ScopeWrite
}

func (s Scope) OAuth() string {
	if s == ScopeWrite {
		return OAuthRead + " " + OAuthWrite
	}

	return OAuthRead
}

func (s Scope) Allows(other Scope) bool {
	return s == ScopeWrite || other == ScopeRead
}

type Kind string

const (
	Personal Kind = "personal"
	OAuth    Kind = "oauth"
)

type Token struct {
	ID               uuid.UUID
	UserID           uuid.UUID
	Kind             Kind
	Name             string
	ClientID         string
	Scope            Scope
	Prefix           string
	AccessHash       []byte
	AccessExpiresAt  *time.Time
	RefreshHash      []byte
	RefreshExpiresAt *time.Time
	CreatedAt        time.Time
	LastUsedAt       *time.Time
}

func (t Token) AccessValid(now time.Time) bool {
	return t.AccessExpiresAt == nil || now.Before(*t.AccessExpiresAt)
}

type Client struct {
	ID           string
	Name         string
	RedirectURIs []string
	CreatedAt    time.Time
}

type Request struct {
	ID          string
	ClientID    string
	RedirectURI string
	State       string
	Challenge   string
	Scope       Scope
	CreatedAt   time.Time
	ExpiresAt   time.Time
}

type Code struct {
	Hash        []byte
	ClientID    string
	UserID      uuid.UUID
	RedirectURI string
	Challenge   string
	Scope       Scope
	ExpiresAt   time.Time
}

type Principal struct {
	UserID  uuid.UUID
	Scope   Scope
	TokenID uuid.UUID
}

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

func Hash(secret string) []byte {
	sum := sha256.Sum256([]byte(secret))
	return sum[:]
}

const (
	MaxNameRunes    = 100
	MaxRedirectURIs = 10
	maxURILength    = 2048
)

func CleanName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	switch {
	case name == "":
		return "", &ValidationError{Message: "name is required"}
	case utf8.RuneCountInString(name) > MaxNameRunes:
		return "", &ValidationError{Message: "name is too long"}
	}

	for _, r := range name {
		if unicode.IsControl(r) {
			return "", &ValidationError{Message: "name contains control characters"}
		}
	}

	return name, nil
}

var blockedSchemes = []string{
	"javascript", "data", "file", "vbscript", "about", "blob", "filesystem", "ftp", "ws", "wss",
}

var schemePattern = regexp.MustCompile(`^[a-z][a-z0-9+.-]{1,63}$`)

func ValidateRedirectURI(raw string) error {
	if raw == "" || len(raw) > maxURILength {
		return &ValidationError{Message: "redirect uri is empty or too long"}
	}

	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Fragment != "" || strings.Contains(raw, "#") {
		return &ValidationError{Message: "redirect uri must be an absolute uri without a fragment"}
	}

	scheme := strings.ToLower(u.Scheme)
	switch {
	case scheme == "https":
		if u.Host == "" || u.User != nil {
			return &ValidationError{Message: "https redirect uri needs a host and no credentials"}
		}
	case scheme == "http":
		if !loopback(u.Hostname()) || u.User != nil {
			return &ValidationError{Message: "http redirect uris are only allowed for localhost"}
		}
	case slices.Contains(blockedSchemes, scheme) || !schemePattern.MatchString(scheme):
		return &ValidationError{Message: "redirect uri scheme is not allowed"}
	}

	return nil
}

func loopback(host string) bool {
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}

func RedirectMatches(registered []string, requested string) bool {
	if slices.Contains(registered, requested) {
		return true
	}

	req, err := url.Parse(requested)
	if err != nil || req.Scheme != "http" || !loopback(req.Hostname()) {
		return false
	}

	for _, raw := range registered {
		reg, err := url.Parse(raw)
		if err != nil || reg.Scheme != "http" || !loopback(reg.Hostname()) {
			continue
		}

		if reg.Hostname() == req.Hostname() && reg.Path == req.Path && reg.RawQuery == req.RawQuery {
			return true
		}
	}

	return false
}

var verifierPattern = regexp.MustCompile(`^[A-Za-z0-9._~-]{43,128}$`)

var challengePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)

func ValidChallenge(challenge string) bool {
	return challengePattern.MatchString(challenge)
}

func VerifyPKCE(verifier, challenge string) bool {
	if !verifierPattern.MatchString(verifier) {
		return false
	}

	sum := sha256.Sum256([]byte(verifier))
	computed := base64.RawURLEncoding.EncodeToString(sum[:])

	return subtle.ConstantTimeCompare([]byte(computed), []byte(challenge)) == 1
}
