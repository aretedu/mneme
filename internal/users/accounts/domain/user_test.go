package domain_test

import (
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/users/accounts/domain"
)

var now = time.Date(2026, 11, 11, 12, 0, 0, 0, time.UTC)

func profile() domain.ExternalProfile {
	return domain.ExternalProfile{Provider: "google", Subject: "1234", Email: "ada@example.com", Name: "Ada Lovelace", Picture: "https://lh3.googleusercontent.com/a/x"}
}

func TestNewUser(t *testing.T) {
	id := uuid.New()

	user, identity, err := domain.NewUser(id, profile(), now)

	require.NoError(t, err)
	require.Equal(t, domain.User{ID: id, DisplayName: "Ada Lovelace", AvatarURL: "https://lh3.googleusercontent.com/a/x", CreatedAt: now, UpdatedAt: now, Role: domain.RoleUser}, user)
	require.Equal(t, domain.Identity{Provider: "google", Subject: "1234", UserID: id, Email: "ada@example.com", CreatedAt: now, LastSignInAt: now}, identity)
}

func TestNewUserDisplayNameFallbacks(t *testing.T) {
	tests := []struct {
		name  string
		edit  func(*domain.ExternalProfile)
		wants string
	}{
		{"collapses whitespace", func(p *domain.ExternalProfile) { p.Name = "  Ada \n Lovelace " }, "Ada Lovelace"},
		{"email local part", func(p *domain.ExternalProfile) { p.Name = " " }, "ada"},
		{"too long name", func(p *domain.ExternalProfile) { p.Name = strings.Repeat("я", domain.MaxDisplayNameRunes+1) }, "ada"},
		{"nothing usable", func(p *domain.ExternalProfile) { p.Name, p.Email = "", "" }, "mneme user"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := profile()
			tt.edit(&p)

			user, _, err := domain.NewUser(uuid.New(), p, now)

			require.NoError(t, err)
			require.Equal(t, tt.wants, user.DisplayName)
		})
	}
}

func TestNewUserDropsUnsafeAvatars(t *testing.T) {
	for _, raw := range []string{"http://example.com/a.png", "javascript:alert(1)", "https://", "https://x/" + strings.Repeat("a", domain.MaxAvatarURLLength)} {
		p := profile()
		p.Picture = raw

		user, _, err := domain.NewUser(uuid.New(), p, now)

		require.NoError(t, err)
		require.Empty(t, user.AvatarURL, raw)
	}
}

func TestNewUserRequiresIdentity(t *testing.T) {
	_, _, err := domain.NewUser(uuid.Nil(), profile(), now)
	require.ErrorIs(t, err, domain.ErrInvalid)

	p := profile()
	p.Subject = " "
	_, _, err = domain.NewUser(uuid.New(), p, now)
	require.EqualError(t, err, "provider and subject are required")
}

func TestRename(t *testing.T) {
	user, _, err := domain.NewUser(uuid.New(), profile(), now)
	require.NoError(t, err)
	later := now.Add(time.Hour)

	require.NoError(t, user.Rename("  Countess  of Lovelace ", later))
	require.Equal(t, "Countess of Lovelace", user.DisplayName)
	require.Equal(t, later, user.UpdatedAt)

	before := user
	require.ErrorIs(t, user.Rename(" ", later.Add(time.Hour)), domain.ErrInvalid)
	require.ErrorIs(t, user.Rename(strings.Repeat("x", domain.MaxDisplayNameRunes+1), later), domain.ErrInvalid)
	require.Equal(t, before, user)
}
