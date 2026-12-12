package domain

import (
	"errors"
	"time"
	"uuid"
)

var ErrNotFound = errors.New("journal entry not found")

type Outcome string

const (
	Pending Outcome = "pending"
	OK      Outcome = "ok"
	Failed  Outcome = "failed"
)

type Action struct {
	ID           uuid.UUID
	AdminID      uuid.UUID
	TargetUserID uuid.UUID
	TargetName   string
	Action       string
	Reason       string
	Payload      map[string]any
	Outcome      Outcome
	Error        string
	At           time.Time
	FinishedAt   *time.Time
}

type View struct {
	ID           uuid.UUID
	AdminID      uuid.UUID
	TargetUserID uuid.UUID
	Section      string
	At           time.Time
}
