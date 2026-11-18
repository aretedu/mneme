package postgres_test

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-kit/pgtest"

	"github.com/aretedu/mneme-users/internal/agents/adapter/out/postgres"
	"github.com/aretedu/mneme-users/internal/agents/domain"
)

const testDatabaseURLEnv = "MNEME_AGENTS_TEST_DATABASE_URL"

var base = time.Date(2026, 11, 17, 12, 0, 0, 0, time.UTC)

func newDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	return pgtest.New(t, testDatabaseURLEnv, "agents", "migrations")
}

func newRepository(t *testing.T) *postgres.Repository {
	t.Helper()
	return postgres.NewRepository(newDatabase(t))
}

func TestClientsRequestsAndCodes(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	client := domain.Client{ID: "mcp_a", Name: "Claude", RedirectURIs: []string{"https://claude.ai/cb", "http://localhost/cb"}, CreatedAt: base}
	require.NoError(t, repo.InsertClient(ctx, client))
	got, err := repo.GetClient(ctx, "mcp_a")
	require.NoError(t, err)
	require.Equal(t, client, got)
	_, err = repo.GetClient(ctx, "mcp_b")
	require.ErrorIs(t, err, domain.ErrNotFound)

	request := domain.Request{ID: "req1", ClientID: "mcp_a", RedirectURI: "https://claude.ai/cb", State: "s", Challenge: "c", Scope: domain.ScopeWrite, CreatedAt: base, ExpiresAt: base.Add(10 * time.Minute)}
	require.NoError(t, repo.InsertRequest(ctx, request))
	_, err = repo.GetRequest(ctx, "req1", base.Add(11*time.Minute))
	require.ErrorIs(t, err, domain.ErrNotFound)
	gotRequest, err := repo.GetRequest(ctx, "req1", base)
	require.NoError(t, err)
	require.Equal(t, request, gotRequest)
	_, err = repo.TakeRequest(ctx, "req1", base)
	require.NoError(t, err)
	_, err = repo.TakeRequest(ctx, "req1", base)
	require.ErrorIs(t, err, domain.ErrNotFound)

	user := uuid.NewV7()
	code := domain.Code{Hash: domain.Hash("code"), ClientID: "mcp_a", UserID: user, RedirectURI: "https://claude.ai/cb", Challenge: "c", Scope: domain.ScopeRead, ExpiresAt: base.Add(time.Minute)}
	require.NoError(t, repo.InsertCode(ctx, code))
	gotCode, err := repo.TakeCode(ctx, domain.Hash("code"))
	require.NoError(t, err)
	require.Equal(t, code, gotCode)
	_, err = repo.TakeCode(ctx, domain.Hash("code"))
	require.ErrorIs(t, err, domain.ErrNotFound)

	require.NoError(t, repo.DeleteStaleClients(ctx, base.Add(time.Hour)))
	_, err = repo.GetClient(ctx, "mcp_a")
	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestTokens(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	require.NoError(t, repo.InsertClient(ctx, domain.Client{ID: "mcp_a", Name: "Claude", RedirectURIs: []string{"https://claude.ai/cb"}, CreatedAt: base}))
	user := uuid.NewV7()
	access, refresh := base.Add(time.Hour), base.Add(720*time.Hour)
	oauth := domain.Token{ID: uuid.NewV7(), UserID: user, Kind: domain.OAuth, Name: "Claude", ClientID: "mcp_a", Scope: domain.ScopeWrite, Prefix: "mneme_at_SECRE", AccessHash: domain.Hash("a1"), AccessExpiresAt: &access, RefreshHash: domain.Hash("r1"), RefreshExpiresAt: &refresh, CreatedAt: base}
	personal := domain.Token{ID: uuid.NewV7(), UserID: user, Kind: domain.Personal, Name: "laptop", Scope: domain.ScopeRead, Prefix: "mneme_pat_SECR", AccessHash: domain.Hash("p1"), CreatedAt: base.Add(time.Second)}
	require.NoError(t, repo.InsertToken(ctx, oauth))
	require.NoError(t, repo.InsertToken(ctx, personal))

	got, err := repo.FindByAccess(ctx, domain.Hash("a1"))
	require.NoError(t, err)
	require.Equal(t, oauth, got)
	got, err = repo.FindByRefresh(ctx, domain.Hash("r1"))
	require.NoError(t, err)
	require.Equal(t, oauth.ID, got.ID)
	n, err := repo.CountPersonal(ctx, user)
	require.NoError(t, err)
	require.Equal(t, 1, n)

	rotated := oauth
	rotated.AccessHash, rotated.RefreshHash, rotated.Prefix = domain.Hash("a2"), domain.Hash("r2"), "mneme_at_OTHER"
	require.NoError(t, repo.RotateToken(ctx, oauth.ID, domain.Hash("r1"), rotated))
	require.ErrorIs(t, repo.RotateToken(ctx, oauth.ID, domain.Hash("r1"), rotated), domain.ErrNotFound)
	_, err = repo.FindByAccess(ctx, domain.Hash("a1"))
	require.ErrorIs(t, err, domain.ErrNotFound)

	require.NoError(t, repo.TouchToken(ctx, personal.ID, base.Add(time.Hour)))
	list, err := repo.ListTokens(ctx, user)
	require.NoError(t, err)
	require.Len(t, list, 2)
	require.Equal(t, personal.ID, list[0].ID)
	require.Equal(t, base.Add(time.Hour), *list[0].LastUsedAt)

	require.NoError(t, repo.RevokeByHash(ctx, domain.Hash("r2")))
	require.ErrorIs(t, repo.DeleteToken(ctx, uuid.NewV7(), personal.ID), domain.ErrNotFound)
	require.NoError(t, repo.DeleteExpired(ctx, base.Add(10000*time.Hour)))
	list, err = repo.ListTokens(ctx, user)
	require.NoError(t, err)
	require.Len(t, list, 1)
	require.NoError(t, repo.DeleteUserData(ctx, user))
	list, err = repo.ListTokens(ctx, user)
	require.NoError(t, err)
	require.Empty(t, list)
}
