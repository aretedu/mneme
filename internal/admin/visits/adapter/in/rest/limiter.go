package rest

import (
	"sync"
	"time"
)

const maxTracked = 10000

type limiter struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	now    func() time.Time
	seen   map[string]*bucket
}

type bucket struct {
	start time.Time
	count int
}

func newLimiter(limit int, window time.Duration, now func() time.Time) *limiter {
	return &limiter{limit: limit, window: window, now: now, seen: map[string]*bucket{}}
}

func (l *limiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()

	b, ok := l.seen[key]
	if !ok || now.Sub(b.start) >= l.window {
		if !ok && len(l.seen) >= maxTracked {
			l.sweep(now)
		}

		l.seen[key] = &bucket{start: now, count: 1}

		return true
	}

	if b.count >= l.limit {
		return false
	}

	b.count++

	return true
}

func (l *limiter) sweep(now time.Time) {
	for key, b := range l.seen {
		if now.Sub(b.start) >= l.window {
			delete(l.seen, key)
		}
	}

	if len(l.seen) >= maxTracked {
		clear(l.seen)
	}
}
