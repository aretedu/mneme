package audit_test

import (
	"context"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/metadata"

	"github.com/aretedu/mneme-kit/audit"
	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/pgtest"
)

const testDatabaseURLEnv = "MNEME_KIT_TEST_DATABASE_URL"

func TestActorDefaultsToUserThenSystem(t *testing.T) {
	id := uuid.New()

	require.Equal(t, audit.Actor{Type: audit.ActorSystem}, audit.ActorFrom(context.Background()))
	require.Equal(t, audit.Actor{Type: audit.ActorUser, ID: id.String()}, audit.ActorFrom(auth.WithUserID(context.Background(), id)))

	agent := audit.Actor{Type: audit.ActorAgent, ID: "t"}
	require.Equal(t, agent, audit.ActorFrom(audit.WithActor(auth.WithUserID(context.Background(), id), agent)))
}

func TestActorMetadataRoundTrip(t *testing.T) {
	admin := uuid.New()
	out, _ := metadata.FromOutgoingContext(audit.OutgoingAdmin(context.Background(), admin))

	got, ok := audit.ActorFromIncoming(metadata.NewIncomingContext(context.Background(), out))

	require.True(t, ok)
	require.Equal(t, audit.Actor{Type: audit.ActorAdmin, ID: admin.String()}, got)

	out, _ = metadata.FromOutgoingContext(audit.OutgoingActor(context.Background(), audit.Actor{Type: audit.ActorAgent, ID: "assistant"}))
	got, ok = audit.ActorFromIncoming(metadata.NewIncomingContext(context.Background(), out))
	require.True(t, ok)
	require.Equal(t, audit.ActorAgent, got.Type)

	for _, bad := range []string{"admin:x", "user:" + admin.String(), "root:1", ""} {
		_, ok = audit.ActorFromIncoming(metadata.NewIncomingContext(context.Background(), metadata.Pairs(audit.ActorMetadataKey, bad)))
		require.False(t, ok, bad)
	}
}

func TestStoreRecordsListsAndDeletes(t *testing.T) {
	pool := pgtest.New(t, testDatabaseURLEnv, "audit", "migrations")
	store := audit.NewStore(pool, "cards")
	ctx := context.Background()
	user, other := uuid.New(), uuid.New()

	store.Record(auth.WithUserID(ctx, user), user, "deck_created", audit.Subject{Type: "deck", ID: "d1"}, map[string]any{"title": "a"})
	time.Sleep(2 * time.Millisecond)
	store.Record(ctx, user, "deck_deleted", audit.Subject{Type: "deck", ID: "d1"}, nil)
	store.Record(ctx, user, "too_big", audit.Subject{}, map[string]any{"x": strings.Repeat("a", 5000)})
	store.Record(ctx, other, "deck_created", audit.Subject{}, nil)

	events, err := store.List(ctx, audit.Query{UserID: user})
	require.NoError(t, err)
	require.Len(t, events, 3)
	require.Equal(t, "too_big", events[0].Kind)
	require.Empty(t, events[0].Data)
	require.Equal(t, "cards", events[2].Service)
	require.Equal(t, audit.ActorUser, events[2].Actor.Type)
	require.Equal(t, "a", events[2].Data["title"])

	page, err := store.List(ctx, audit.Query{UserID: user, Before: events[0].At, BeforeID: events[0].ID, Limit: 1})
	require.NoError(t, err)
	require.Len(t, page, 1)
	require.Equal(t, "deck_deleted", page[0].Kind)

	filtered, err := store.List(ctx, audit.Query{UserID: user, Kinds: []string{"deck_created"}})
	require.NoError(t, err)
	require.Len(t, filtered, 1)

	n, err := store.DeleteUser(ctx, user)
	require.NoError(t, err)
	require.EqualValues(t, 3, n)

	n, err = store.Purge(ctx, time.Now().Add(time.Hour))
	require.NoError(t, err)
	require.EqualValues(t, 1, n)
}

func TestListNeedsUser(t *testing.T) {
	_, err := audit.NewStore(nil, "x").List(context.Background(), audit.Query{})
	require.ErrorIs(t, err, audit.ErrInvalidQuery)
}
