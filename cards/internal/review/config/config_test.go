package config_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-cards/internal/review/config"
	"github.com/aretedu/mneme-cards/internal/review/domain"
)

func TestValidateAcceptsValidConfig(t *testing.T) {
	err := config.Config{MaxBodyBytes: 1, DatabaseURL: "postgres://localhost/review"}.Validate()

	require.NoError(t, err)
}

func TestValidateRejectsBlankDatabaseURL(t *testing.T) {
	err := config.Config{MaxBodyBytes: 1, DatabaseURL: "   "}.Validate()

	require.ErrorContains(t, err, "database url is required")
}

func TestValidateRejectsNonPositiveLimit(t *testing.T) {
	for _, limit := range []int64{0, -1} {
		err := config.Config{MaxBodyBytes: limit, DatabaseURL: "postgres://localhost/review"}.Validate()

		require.ErrorContains(t, err, "max body bytes must be positive")
	}
}

func TestValidateReportsEveryProblem(t *testing.T) {
	err := config.Config{}.Validate()

	require.ErrorContains(t, err, "max body bytes must be positive")
	require.ErrorContains(t, err, "database url is required")
}

func TestValidateRejectsNegativeNewCardsPerDay(t *testing.T) {
	err := config.Config{MaxBodyBytes: 1, DatabaseURL: "postgres://localhost/review", NewCardsPerDay: -1}.Validate()

	require.ErrorContains(t, err, "new cards per day must not be negative")
}

func TestValidateAllowsZeroNewCardsPerDay(t *testing.T) {
	require.NoError(t, config.Config{MaxBodyBytes: 1, DatabaseURL: "postgres://localhost/review"}.Validate())
}

func TestDefaultsFallBackToFSRS(t *testing.T) {
	cfg := config.Config{MaxBodyBytes: 1, DatabaseURL: "postgres://localhost/review"}

	require.Equal(t, domain.AlgorithmFSRS, cfg.DefaultAlgorithm())
	require.Equal(t, domain.Settings{Algorithm: domain.AlgorithmAuto, Retention: domain.DefaultRetention}, cfg.Defaults())
}

func TestValidateRejectsBadAlgorithmSettings(t *testing.T) {
	for name, cfg := range map[string]config.Config{
		"auto is not a default": {Algorithm: "auto"},
		"unknown algorithm":     {Algorithm: "anki"},
		"retention":             {Retention: 0.5},
		"retire after":          {RetireAfter: 99},
	} {
		t.Run(name, func(t *testing.T) {
			cfg.MaxBodyBytes = 1
			cfg.DatabaseURL = "postgres://localhost/review"

			require.Error(t, cfg.Validate())
		})
	}
}
