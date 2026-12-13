package usecase_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-cards/internal/plugins"
	"github.com/aretedu/mneme-cards/internal/plugins/builtin"
)

func testPlugins(t *testing.T) *plugins.Module {
	t.Helper()
	m, err := plugins.NewWith(builtin.Manifests(), nil)
	require.NoError(t, err)

	return m
}
