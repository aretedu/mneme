package skill_test

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-assistant/internal/skill"
)

func serve(t *testing.T, target string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	m, err := skill.New("https://mneme.test/")
	require.NoError(t, err)
	mux := http.NewServeMux()
	m.Routes(mux)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, http.NoBody)
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	return rec
}

func TestSkillMarkdown(t *testing.T) {
	rec := serve(t, "/skill/SKILL.md", nil)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "text/markdown; charset=utf-8", rec.Header().Get("Content-Type"))
	body := rec.Body.String()
	require.True(t, strings.HasPrefix(body, "---\nname: mneme-decks\n"))
	require.Contains(t, body, "https://mneme.test/mcp")
	require.NotContains(t, body, "<mneme origin>")

	again := serve(t, "/skill/SKILL.md", map[string]string{"If-None-Match": rec.Header().Get("ETag")})
	require.Equal(t, http.StatusNotModified, again.Code)
}

func TestSchemaAndExamplesAreValidJSON(t *testing.T) {
	for _, target := range []string{"/skill/schema.json", "/skill/examples/words.json", "/skill/examples/math.json"} {
		rec := serve(t, target, nil)
		require.Equal(t, http.StatusOK, rec.Code, target)
		require.True(t, json.Valid(rec.Body.Bytes()), target)
	}

	require.Equal(t, http.StatusNotFound, serve(t, "/skill/examples/nope.json", nil).Code)
}

func TestSkillArchive(t *testing.T) {
	rec := serve(t, "/skill/mneme-decks-skill.zip", nil)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Header().Get("Content-Disposition"), "mneme-decks-skill.zip")

	r, err := zip.NewReader(bytes.NewReader(rec.Body.Bytes()), int64(rec.Body.Len()))
	require.NoError(t, err)
	names := map[string]string{}

	for _, f := range r.File {
		rc, err := f.Open()
		require.NoError(t, err)
		body, err := io.ReadAll(rc)
		require.NoError(t, err)
		names[f.Name] = string(body)
	}

	require.Contains(t, names, "mneme-decks/SKILL.md")
	require.Contains(t, names, "mneme-decks/schema.json")
	require.Contains(t, names, "mneme-decks/examples/words.json")
	require.Contains(t, names["mneme-decks/SKILL.md"], "https://mneme.test/mcp")
}
