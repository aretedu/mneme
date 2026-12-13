package domain

import (
	"time"
	"uuid"
)

type LogEntry struct {
	ID                   uuid.UUID
	UserID               uuid.UUID
	CardID               uuid.UUID
	Grade                Grade
	WasNew               bool
	PreviousIntervalDays int
	IntervalDays         int
	Ease                 float64
	Algorithm            Algorithm
	Stability            float64
	Difficulty           float64
	ReviewedAt           time.Time
}

func NewLogEntry(id uuid.UUID, before, after State, grade Grade, algorithm Algorithm) LogEntry {
	return LogEntry{
		ID:                   id,
		UserID:               after.UserID,
		CardID:               after.CardID,
		Grade:                grade,
		WasNew:               before.IsNew(),
		PreviousIntervalDays: before.IntervalDays,
		IntervalDays:         after.IntervalDays,
		Ease:                 after.Ease,
		Algorithm:            algorithm,
		Stability:            after.Stability,
		Difficulty:           after.Difficulty,
		ReviewedAt:           after.ReviewedAt,
	}
}
