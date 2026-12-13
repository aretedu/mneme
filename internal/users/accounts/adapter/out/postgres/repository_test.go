package postgres_test

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/users/accounts/adapter/out/postgres"
	"github.com/aretedu/mneme/internal/users/accounts/domain"
	"github.com/aretedu/mneme/kit/pgtest"
)

const testDatabaseURLEnv = "MNEME_ACCOUNTS_TEST_DATABASE_URL"

var base = time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)

func newDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	return pgtest.New(t, testDatabaseURLEnv, "accounts", "migrations")
}

func newRepository(t *testing.T) *postgres.Repository {
	t.Helper()
	return postgres.NewRepository(newDatabase(t))
}

func newUser(t *testing.T, subject string) (domain.User, domain.Identity) {
	t.Helper()
	user, identity, err := domain.NewUser(uuid.NewV7(), domain.ExternalProfile{Provider: "google", Subject: subject, Email: subject + "@example.com", Name: "User " + subject}, base)
	require.NoError(t, err)

	return user, identity
}

func TestRepositoryCreateFindTouch(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	user, identity := newUser(t, "a")

	_, found, err := repo.FindByIdentity(ctx, "google", "a")
	require.NoError(t, err)
	require.False(t, found)

	require.NoError(t, repo.Create(ctx, user, identity))

	got, found, err := repo.FindByIdentity(ctx, "google", "a")
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, user, got)

	require.NoError(t, repo.TouchIdentity(ctx, "google", "a", "new@example.com", base.Add(time.Hour)))
	require.ErrorIs(t, repo.TouchIdentity(ctx, "google", "missing", "x", base), domain.ErrNotFound)
}

func TestRepositoryCreateConflictKeepsNothing(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	first, identity := newUser(t, "a")
	require.NoError(t, repo.Create(ctx, first, identity))
	second, duplicate := newUser(t, "a")

	err := repo.Create(ctx, second, duplicate)

	require.ErrorIs(t, err, domain.ErrConflict)
	_, err = repo.Get(ctx, second.ID)
	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestRepositoryGetListUpdateDelete(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	a, ia := newUser(t, "a")
	b, ib := newUser(t, "b")
	require.NoError(t, repo.Create(ctx, a, ia))
	require.NoError(t, repo.Create(ctx, b, ib))

	got, err := repo.List(ctx, []uuid.UUID{a.ID, b.ID, uuid.NewV7()})
	require.NoError(t, err)
	require.ElementsMatch(t, []domain.User{a, b}, got)

	require.NoError(t, a.Rename("Renamed", base.Add(time.Hour)))
	require.NoError(t, repo.Update(ctx, a))
	stored, err := repo.Get(ctx, a.ID)
	require.NoError(t, err)
	require.Equal(t, a, stored)

	require.NoError(t, repo.Delete(ctx, a.ID))
	_, found, err := repo.FindByIdentity(ctx, "google", "a")
	require.NoError(t, err)
	require.False(t, found)
	require.ErrorIs(t, repo.Delete(ctx, a.ID), domain.ErrNotFound)
	require.ErrorIs(t, repo.Update(ctx, a), domain.ErrNotFound)
}

func TestRepositorySearchRoleAndBlock(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	ada, adaIdentity := newUser(t, "ada")
	bob, bobIdentity := newUser(t, "bob_x")
	bob.CreatedAt = base.Add(time.Minute)

	require.NoError(t, repo.Create(ctx, ada, adaIdentity))
	require.NoError(t, repo.Create(ctx, bob, bobIdentity))

	all, total, err := repo.Search(ctx, "", 10, 0)
	require.NoError(t, err)
	require.EqualValues(t, 2, total)
	require.Equal(t, bob.ID, all[0].ID)

	byEmail, total, err := repo.Search(ctx, "ADA@example", 10, 0)
	require.NoError(t, err)
	require.EqualValues(t, 1, total)
	require.Equal(t, ada.ID, byEmail[0].ID)

	byID, _, err := repo.Search(ctx, bob.ID.String(), 10, 0)
	require.NoError(t, err)
	require.Len(t, byID, 1)

	wildcard, total, err := repo.Search(ctx, "_", 10, 0)
	require.NoError(t, err)
	require.EqualValues(t, 1, total)
	require.Equal(t, bob.ID, wildcard[0].ID)

	ids, err := repo.FindIDsByEmail(ctx, "Ada@Example.com")
	require.NoError(t, err)
	require.Equal(t, []uuid.UUID{ada.ID}, ids)

	identities, err := repo.Identities(ctx, []uuid.UUID{ada.ID, bob.ID})
	require.NoError(t, err)
	require.Len(t, identities, 2)

	require.NoError(t, repo.SetRole(ctx, ada.ID, domain.RoleAdmin, base.Add(time.Hour)))
	blockedAt := base.Add(2 * time.Hour)
	require.NoError(t, repo.SetBlocked(ctx, ada.ID, &blockedAt, "spam", blockedAt))

	got, err := repo.Get(ctx, ada.ID)
	require.NoError(t, err)
	require.Equal(t, domain.RoleAdmin, got.Role)
	require.True(t, got.Blocked())
	require.Equal(t, "spam", got.BlockedReason)

	require.NoError(t, repo.SetBlocked(ctx, ada.ID, nil, "", base.Add(3*time.Hour)))
	got, err = repo.Get(ctx, ada.ID)
	require.NoError(t, err)
	require.False(t, got.Blocked())

	require.ErrorIs(t, repo.SetRole(ctx, uuid.New(), domain.RoleAdmin, base), domain.ErrNotFound)
}
