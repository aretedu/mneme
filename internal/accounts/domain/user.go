package domain

import (
	"net/url"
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

type User struct {
	ID          uuid.UUID
	DisplayName string
	AvatarURL   string
	CreatedAt   time.Time
	UpdatedAt   time.Time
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
