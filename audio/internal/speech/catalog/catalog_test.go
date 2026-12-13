package catalog_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-audio/internal/speech/catalog"
)

func TestCatalogIsValid(t *testing.T) {
	voices, err := catalog.Voices()

	require.NoError(t, err)
	require.NotEmpty(t, voices)

	languages := map[string]int{}
	for _, v := range voices {
		languages[v.Language]++
	}

	for _, v := range voices {
		for language := range languages {
			if language != v.Language {
				require.Contains(t, v.Partners, language, v.ID)
			}
		}
	}

	require.Positive(t, languages["uk"])
	require.Positive(t, languages["en"])
	require.Less(t, len(catalog.Archives(voices)), len(voices))
}

func TestInstalledChecksModelFiles(t *testing.T) {
	voices, err := catalog.Voices()
	require.NoError(t, err)
	dir := t.TempDir()
	model := filepath.Join(dir, voices[0].Model)
	require.NoError(t, os.MkdirAll(model, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(model, voices[0].ModelFile), []byte("x"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(model, "tokens.txt"), []byte("x"), 0o644))

	installed, missing := catalog.Installed(voices, dir)

	for _, v := range installed {
		require.Equal(t, voices[0].Model, v.Model)
	}

	require.NotEmpty(t, installed)
	require.Len(t, missing, len(voices)-len(installed))
}
