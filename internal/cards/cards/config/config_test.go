package config_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/cards/cards/config"
)

func TestValidateAcceptsValidConfig(t *testing.T) {
	err := config.Config{MaxBodyBytes: 1, MaxImageBytes: 1}.Validate()

	require.NoError(t, err)
}

func TestValidateRejectsNonPositiveLimit(t *testing.T) {
	for _, limit := range []int64{0, -1} {
		err := config.Config{MaxBodyBytes: limit}.Validate()

		require.ErrorContains(t, err, "max body bytes must be positive")
	}
}

func TestValidateReportsEveryProblem(t *testing.T) {
	err := config.Config{}.Validate()

	require.ErrorContains(t, err, "max body bytes must be positive")
}
