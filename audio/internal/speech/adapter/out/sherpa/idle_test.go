package sherpa

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestIdle(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	ttl := 5 * time.Minute

	cases := []struct {
		name     string
		lastUsed time.Time
		busy     int
		ttl      time.Duration
		want     bool
	}{
		{"never used", time.Time{}, 0, ttl, false},
		{"used recently", now.Add(-4 * time.Minute), 0, ttl, false},
		{"idle for the whole window", now.Add(-5 * time.Minute), 0, ttl, true},
		{"idle but still generating", now.Add(-10 * time.Minute), 1, ttl, false},
		{"unloading switched off", now.Add(-time.Hour), 0, 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, idle(tc.lastUsed, tc.busy, tc.ttl, now))
		})
	}
}

func TestCheckEvery(t *testing.T) {
	require.Equal(t, 30*time.Second, checkEvery(5*time.Minute))
	require.Equal(t, 6*time.Second, checkEvery(time.Minute))
	require.Equal(t, time.Second, checkEvery(2*time.Second))
}
