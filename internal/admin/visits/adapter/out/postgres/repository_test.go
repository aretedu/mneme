package postgres_test

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/admin/visits/adapter/out/postgres"
	"github.com/aretedu/mneme/internal/admin/visits/domain"
	"github.com/aretedu/mneme/kit/pgtest"
)

func view(visitor uuid.UUID, user *uuid.UUID, at time.Time, path, referrer string, bot bool) domain.View {
	return domain.View{
		ID: uuid.NewV7(), VisitorID: visitor, UserID: user, At: at, Path: path, Referrer: referrer,
		IP: "203.0.113.7", Country: "UA", UserAgent: "Firefox", Bot: bot,
	}
}

func TestVisitsRoundTrip(t *testing.T) {
	repo := postgres.NewRepository(pgtest.New(t, "MNEME_ADMIN_TEST_DATABASE_URL", "visits", "migrations"))
	ctx := context.Background()
	day := time.Date(2026, 12, 16, 22, 30, 0, 0, time.UTC)
	guest, member, crawler := uuid.NewV4(), uuid.NewV4(), uuid.NewV4()
	user := uuid.NewV7()

	require.NoError(t, repo.Record(ctx, view(guest, nil, day, "/", "https://www.google.com/", false)))
	require.NoError(t, repo.Record(ctx, view(guest, nil, day.Add(time.Hour), "/registry", "", false)))
	require.NoError(t, repo.Record(ctx, view(member, nil, day.Add(2*time.Hour), "/", "", false)))
	require.NoError(t, repo.Record(ctx, view(member, &user, day.Add(3*time.Hour), "/decks", "", false)))
	require.NoError(t, repo.Record(ctx, view(crawler, nil, day.Add(4*time.Hour), "/", "", true)))

	v, err := repo.Visitor(ctx, member)
	require.NoError(t, err)
	assert.Equal(t, 2, v.Views)
	require.NotNil(t, v.UserID)
	assert.Equal(t, user, *v.UserID)
	assert.True(t, v.FirstSeenAt.Equal(day.Add(2*time.Hour)))
	assert.True(t, v.LastSeenAt.Equal(day.Add(3*time.Hour)))

	_, err = repo.Visitor(ctx, uuid.NewV4())
	require.ErrorIs(t, err, domain.ErrNotFound)

	guests, err := repo.Visitors(ctx, domain.Filter{Kind: domain.KindGuests, Limit: 10})
	require.NoError(t, err)
	require.Len(t, guests, 1)
	assert.Equal(t, guest, guests[0].ID)

	bots, err := repo.Visitors(ctx, domain.Filter{Kind: domain.KindBots, Limit: 10})
	require.NoError(t, err)
	require.Len(t, bots, 1)

	all, err := repo.Visitors(ctx, domain.Filter{Limit: 2})
	require.NoError(t, err)
	require.Len(t, all, 2)
	assert.Equal(t, crawler, all[0].ID)

	rest, err := repo.Visitors(ctx, domain.Filter{Limit: 10, Before: all[1].LastSeenAt, BeforeID: all[1].ID})
	require.NoError(t, err)
	require.Len(t, rest, 1)
	assert.Equal(t, guest, rest[0].ID)

	byIP, err := repo.Visitors(ctx, domain.Filter{IP: "203.0.", Limit: 10})
	require.NoError(t, err)
	assert.Len(t, byIP, 3)

	mine, err := repo.UserVisitors(ctx, user, 10)
	require.NoError(t, err)
	require.Len(t, mine, 1)

	views, err := repo.Views(ctx, []uuid.UUID{member}, time.Time{}, 10)
	require.NoError(t, err)
	require.Len(t, views, 2)
	assert.Equal(t, "/decks", views[0].Path)

	kyiv, err := time.LoadLocation("Europe/Kyiv")
	require.NoError(t, err)

	s, err := repo.Summary(ctx, day.Add(-time.Hour), kyiv.String(), 10)
	require.NoError(t, err)
	assert.Equal(t, 3, s.Visitors)
	assert.Equal(t, 1, s.Guests)
	assert.Equal(t, 1, s.Users)
	assert.Equal(t, 1, s.Bots)
	assert.Equal(t, 4, s.Views)
	require.Len(t, s.Days, 1)
	assert.Equal(t, "2026-12-17", s.Days[0].Day.Format(time.DateOnly))
	assert.Equal(t, []domain.Count{{Key: "/", N: 2}, {Key: "/decks", N: 1}, {Key: "/registry", N: 1}}, s.Paths)
	assert.Equal(t, []domain.Count{{Key: "https://www.google.com/", N: 1}}, s.Referrers)
	assert.Equal(t, []domain.Count{{Key: "UA", N: 2}}, s.Countries)

	n, err := repo.DeleteUser(ctx, user)
	require.NoError(t, err)
	assert.Equal(t, 2, n)

	_, err = repo.Visitor(ctx, member)
	require.ErrorIs(t, err, domain.ErrNotFound)

	n, err = repo.Purge(ctx, day.Add(90*time.Minute))
	require.NoError(t, err)
	assert.Equal(t, 3, n)

	left, err := repo.Visitors(ctx, domain.Filter{Limit: 10})
	require.NoError(t, err)
	require.Len(t, left, 1)
	assert.Equal(t, crawler, left[0].ID)
}
