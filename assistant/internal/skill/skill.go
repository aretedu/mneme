package skill

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"
)

//go:embed files
var files embed.FS

const zipName = "mneme-decks-skill.zip"

type Module struct {
	markdown []byte
	schema   []byte
	examples map[string][]byte
	archive  []byte
	built    time.Time
}

func New(origin string) (*Module, error) {
	markdown, err := files.ReadFile("files/SKILL.md")
	if err != nil {
		return nil, fmt.Errorf("read skill: %w", err)
	}

	markdown = bytes.ReplaceAll(markdown, []byte("<mneme origin>"), []byte(strings.TrimRight(origin, "/")))

	schema, err := files.ReadFile("files/schema.json")
	if err != nil {
		return nil, fmt.Errorf("read schema: %w", err)
	}

	examples := map[string][]byte{}

	entries, err := fs.ReadDir(files, "files/examples")
	if err != nil {
		return nil, fmt.Errorf("read examples: %w", err)
	}

	for _, e := range entries {
		body, err := files.ReadFile("files/examples/" + e.Name())
		if err != nil {
			return nil, fmt.Errorf("read example %s: %w", e.Name(), err)
		}

		examples[e.Name()] = body
	}

	m := &Module{
		markdown: markdown, schema: schema, examples: examples,
		built: time.Date(2026, 11, 17, 0, 0, 0, 0, time.UTC),
	}
	if m.archive, err = m.zip(); err != nil {
		return nil, err
	}

	return m, nil
}

func (m *Module) Markdown() string {
	return string(m.markdown)
}

func (m *Module) Schema() string {
	return string(m.schema)
}

func (m *Module) zip() ([]byte, error) {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)

	add := func(name string, body []byte) error {
		f, err := w.CreateHeader(&zip.FileHeader{
			Name: path.Join("mneme-decks", name), Method: zip.Deflate,
			Modified: m.built,
		})
		if err != nil {
			return err
		}

		_, err = f.Write(body)

		return err
	}
	if err := add("SKILL.md", m.markdown); err != nil {
		return nil, fmt.Errorf("zip skill: %w", err)
	}

	if err := add("schema.json", m.schema); err != nil {
		return nil, fmt.Errorf("zip schema: %w", err)
	}

	for name, body := range m.examples {
		if err := add(path.Join("examples", name), body); err != nil {
			return nil, fmt.Errorf("zip example: %w", err)
		}
	}

	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("close zip: %w", err)
	}

	return buf.Bytes(), nil
}

func (m *Module) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /skill/SKILL.md", m.serve("text/markdown; charset=utf-8", "",
		func() []byte { return m.markdown }))
	mux.HandleFunc("GET /skill/schema.json", m.serve("application/schema+json", "", func() []byte { return m.schema }))
	mux.HandleFunc("GET /skill/"+zipName, m.serve("application/zip", zipName, func() []byte { return m.archive }))
	mux.HandleFunc("GET /skill/examples/{name}", func(w http.ResponseWriter, r *http.Request) {
		body, ok := m.examples[r.PathValue("name")]
		if !ok {
			http.NotFound(w, r)
			return
		}

		m.serve("application/json", "", func() []byte { return body })(w, r)
	})
}

func (m *Module) serve(contentType, attachment string, body func() []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		header.Set("Content-Type", contentType)
		header.Set("Cache-Control", "public, max-age=3600")
		content := body()
		sum := sha256.Sum256(content)
		header.Set("ETag", `"`+hex.EncodeToString(sum[:12])+`"`)
		header.Set("Access-Control-Allow-Origin", "*")
		header.Set("X-Content-Type-Options", "nosniff")

		if attachment != "" {
			header.Set("Content-Disposition", `attachment; filename="`+attachment+`"`)
		}

		http.ServeContent(w, r, "", m.built, bytes.NewReader(content))
	}
}
