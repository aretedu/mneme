package usecase_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-cards/internal/plugins"
)

func testPlugins(t *testing.T) *plugins.Module {
	t.Helper()
	m, err := plugins.New()
	require.NoError(t, err)
	return m
}
