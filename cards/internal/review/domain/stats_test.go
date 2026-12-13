package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-cards/internal/review/domain"
)

func TestStartOfDay(t *testing.T) {
	kyiv, err := time.LoadLocation("Europe/Kyiv")
	require.NoError(t, err)
	tests := []struct {
		name string
		at   time.Time
		loc  *time.Location
		want time.Time
	}{
		{name: "utc", at: time.Date(2026, 11, 11, 23, 30, 0, 0, time.UTC), loc: time.UTC, want: time.Date(2026, 11, 11, 0, 0, 0, 0, time.UTC)},
		{name: "kyiv is already tomorrow", at: time.Date(2026, 11, 11, 23, 30, 0, 0, time.UTC), loc: kyiv, want: time.Date(2026, 11, 12, 0, 0, 0, 0, kyiv)},
		{name: "kyiv after dst switch", at: time.Date(2026, 3, 29, 12, 0, 0, 0, time.UTC), loc: kyiv, want: time.Date(2026, 3, 29, 0, 0, 0, 0, kyiv)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := domain.StartOfDay(tt.at, tt.loc)

			require.True(t, tt.want.Equal(got), "want %v, got %v", tt.want, got)
			require.Equal(t, tt.loc, got.Location())
		})
	}
}

func TestRetention(t *testing.T) {
	_, ok := domain.Retention(nil)
	require.False(t, ok)

	_, ok = domain.Retention([]domain.DayStats{{Reviews: 3, NewCards: 3}})
	require.False(t, ok)

	got, ok := domain.Retention([]domain.DayStats{
		{MatureReviews: 6, MatureAgain: 1},
		{MatureReviews: 4, MatureAgain: 1},
	})
	require.True(t, ok)
	require.InDelta(t, 0.8, got, 1e-9)
}
