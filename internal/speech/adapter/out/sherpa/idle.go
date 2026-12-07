package sherpa

import "time"

func idle(lastUsed time.Time, busy int, ttl time.Duration, now time.Time) bool {
	if ttl <= 0 || busy > 0 || lastUsed.IsZero() {
		return false
	}

	return now.Sub(lastUsed) >= ttl
}

func checkEvery(ttl time.Duration) time.Duration {
	return min(max(ttl/10, time.Second), 30*time.Second)
}
