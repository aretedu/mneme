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
	ReviewedAt           time.Time
}

func NewLogEntry(id uuid.UUID, before, after State, grade Grade) LogEntry {
	return LogEntry{
		ID:                   id,
		UserID:               after.UserID,
		CardID:               after.CardID,
		Grade:                grade,
		WasNew:               before.IsNew(),
		PreviousIntervalDays: before.IntervalDays,
		IntervalDays:         after.IntervalDays,
		Ease:                 after.Ease,
		ReviewedAt:           after.ReviewedAt,
	}
}
