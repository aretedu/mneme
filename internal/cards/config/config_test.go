package config_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-cards/internal/cards/config"
)

func TestValidateAcceptsValidConfig(t *testing.T) {
	err := config.Config{MaxBodyBytes: 1, MaxImageBytes: 1, DatabaseURL: "postgres://localhost/cards"}.Validate()

	require.NoError(t, err)
}

func TestValidateRejectsBlankDatabaseURL(t *testing.T) {
	err := config.Config{MaxBodyBytes: 1, DatabaseURL: "   "}.Validate()

	require.ErrorContains(t, err, "database url is required")
}

func TestValidateRejectsNonPositiveLimit(t *testing.T) {
	for _, limit := range []int64{0, -1} {
		err := config.Config{MaxBodyBytes: limit, DatabaseURL: "postgres://localhost/cards"}.Validate()

		require.ErrorContains(t, err, "max body bytes must be positive")
	}
}

func TestValidateReportsEveryProblem(t *testing.T) {
	err := config.Config{}.Validate()

	require.ErrorContains(t, err, "max body bytes must be positive")
	require.ErrorContains(t, err, "database url is required")
}
