package domain_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/cards/review/domain"
)

func TestParseGrade(t *testing.T) {
	for raw, want := range map[string]domain.Grade{
		"again": domain.GradeAgain,
		"hard":  domain.GradeHard,
		"good":  domain.GradeGood,
		"easy":  domain.GradeEasy,
	} {
		t.Run(raw, func(t *testing.T) {
			got, err := domain.ParseGrade(raw)

			require.NoError(t, err)
			require.Equal(t, want, got)
			require.Equal(t, raw, got.String())
			require.True(t, got.Valid())
		})
	}
}

func TestParseGradeRejectsUnknown(t *testing.T) {
	for _, raw := range []string{"", "Good", "1", "perfect"} {
		t.Run(raw, func(t *testing.T) {
			_, err := domain.ParseGrade(raw)

			require.ErrorIs(t, err, domain.ErrInvalid)
			require.EqualError(t, err, "grade must be one of again, hard, good, easy")
		})
	}
}

func TestGradeValid(t *testing.T) {
	require.False(t, domain.Grade(0).Valid())
	require.False(t, domain.Grade(5).Valid())
	require.Equal(t, "unknown", domain.Grade(0).String())
}
