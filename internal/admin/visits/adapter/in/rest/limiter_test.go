package rest

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestLimiterWindow(t *testing.T) {
	now := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	l := newLimiter(2, time.Minute, func() time.Time { return now })

	assert.True(t, l.allow("a"))
	assert.True(t, l.allow("a"))
	assert.False(t, l.allow("a"))
	assert.True(t, l.allow("b"))

	now = now.Add(time.Minute)
	assert.True(t, l.allow("a"))
}

func TestLimiterSweepsWhenFull(t *testing.T) {
	now := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	l := newLimiter(1, time.Minute, func() time.Time { return now })

	for i := range maxTracked {
		l.allow(string(rune(i)))
	}

	now = now.Add(time.Minute)
	assert.True(t, l.allow("new"))
	assert.LessOrEqual(t, len(l.seen), maxTracked)
}
