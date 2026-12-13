package domain

import (
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"
)

const (
	MaxDisplayNameRunes = 100
	MaxAvatarURLLength  = 2048
	fallbackDisplayName = "mneme user"
)

type Role string

const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
)

const MaxBlockReasonRunes = 500

type User struct {
	ID            uuid.UUID
	DisplayName   string
	AvatarURL     string
	CreatedAt     time.Time
	UpdatedAt     time.Time
	Role          Role
	BlockedAt     *time.Time
	BlockedReason string
}

func (u User) Blocked() bool {
	return u.BlockedAt != nil
}

func ParseRole(value string) (Role, error) {
	switch Role(value) {
	case RoleUser, RoleAdmin:
		return Role(value), nil
	}

	return "", &ValidationError{Message: "unknown role " + strconv.Quote(value)}
}

func CleanBlockReason(reason string) (string, error) {
	reason = strings.Join(strings.Fields(reason), " ")
	switch {
	case reason == "":
		return "", &ValidationError{Message: "block reason is required"}
	case utf8.RuneCountInString(reason) > MaxBlockReasonRunes:
		return "", &ValidationError{Message: "block reason is too long"}
	}

	return reason, nil
}

type Identity struct {
	Provider     string
	Subject      string
	UserID       uuid.UUID
	Email        string
	CreatedAt    time.Time
	LastSignInAt time.Time
}

type ExternalProfile struct {
	Provider string
	Subject  string
	Email    string
	Name     string
	Picture  string
}

func NewUser(id uuid.UUID, profile ExternalProfile, now time.Time) (User, Identity, error) {
	if id == uuid.Nil() {
		return User{}, Identity{}, &ValidationError{Message: "id is required"}
	}

	provider := strings.TrimSpace(profile.Provider)

	subject := strings.TrimSpace(profile.Subject)
	if provider == "" || subject == "" {
		return User{}, Identity{}, &ValidationError{Message: "provider and subject are required"}
	}

	user := User{
		ID:          id,
		DisplayName: initialName(profile),
		AvatarURL:   safeAvatar(profile.Picture),
		CreatedAt:   now,
		UpdatedAt:   now,
		Role:        RoleUser,
	}
	identity := Identity{
		Provider:     provider,
		Subject:      subject,
		UserID:       id,
		Email:        strings.TrimSpace(profile.Email),
		CreatedAt:    now,
		LastSignInAt: now,
	}

	return user, identity, nil
}

func (u *User) Rename(name string, now time.Time) error {
	clean, err := normalizeName(name)
	if err != nil {
		return err
	}

	u.DisplayName = clean
	u.UpdatedAt = now

	return nil
}

func normalizeName(name string) (string, error) {
	name = strings.Join(strings.Fields(name), " ")
	switch {
	case name == "":
		return "", &ValidationError{Message: "display name is required"}
	case utf8.RuneCountInString(name) > MaxDisplayNameRunes:
		return "", &ValidationError{Message: "display name is too long"}
	}

	return name, nil
}

func initialName(profile ExternalProfile) string {
	if name, err := normalizeName(profile.Name); err == nil {
		return name
	}

	if local, _, ok := strings.Cut(strings.TrimSpace(profile.Email), "@"); ok {
		if name, err := normalizeName(local); err == nil {
			return name
		}
	}

	return fallbackDisplayName
}

func safeAvatar(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > MaxAvatarURLLength {
		return ""
	}

	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return ""
	}

	return raw
}
