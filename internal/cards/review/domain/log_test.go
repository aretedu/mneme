package domain_test

import (
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/cards/review/domain"
)

func TestNewLogEntry(t *testing.T) {
	id := uuid.New()
	before := reviewed(2, 6, 2.5)
	after := before
	require.NoError(t, after.Answer(domain.GradeEasy, now))

	entry := domain.NewLogEntry(id, before, after, domain.GradeEasy, domain.AlgorithmSM2)

	require.Equal(t, domain.LogEntry{
		ID:                   id,
		UserID:               before.UserID,
		CardID:               before.CardID,
		Grade:                domain.GradeEasy,
		WasNew:               false,
		PreviousIntervalDays: 6,
		IntervalDays:         21,
		Ease:                 after.Ease,
		Algorithm:            domain.AlgorithmSM2,
		ReviewedAt:           now,
	}, entry)
}

func TestNewLogEntryForNewCard(t *testing.T) {
	before := domain.NewState(uuid.New(), uuid.New())
	after := before
	require.NoError(t, after.Answer(domain.GradeGood, now))

	entry := domain.NewLogEntry(uuid.New(), before, after, domain.GradeGood, domain.AlgorithmSM2)

	require.True(t, entry.WasNew)
	require.Zero(t, entry.PreviousIntervalDays)
	require.Equal(t, 1, entry.IntervalDays)
}
