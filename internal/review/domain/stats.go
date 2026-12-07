package domain

import "time"

type DayStats struct {
	Day           time.Time
	Reviews       int
	Again         int
	NewCards      int
	MatureReviews int
	MatureAgain   int
}

func StartOfDay(t time.Time, loc *time.Location) time.Time {
	y, m, d := t.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, loc)
}

func Retention(days []DayStats) (float64, bool) {
	var reviews, again int
	for _, day := range days {
		reviews += day.MatureReviews
		again += day.MatureAgain
	}

	if reviews == 0 {
		return 0, false
	}

	return float64(reviews-again) / float64(reviews), true
}
