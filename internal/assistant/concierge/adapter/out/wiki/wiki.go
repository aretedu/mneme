package wiki

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/aretedu/mneme/internal/assistant/concierge/adapter/out/agent"
	"github.com/aretedu/mneme/kit/fetch"
)

const (
	maxResults = 3
	maxSummary = 900
)

var langs = map[string]bool{"uk": true, "en": true}

type Getter interface {
	Get(ctx context.Context, raw string, allowed func(contentType string) bool) (fetch.File, error)
}

type Wiki struct {
	get Getter
}

var _ agent.Encyclopedia = (*Wiki)(nil)

func New(get Getter) *Wiki {
	return &Wiki{get: get}
}

func jsonOnly(contentType string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(contentType)), "application/json")
}

type searchPage struct {
	Key         string `json:"key"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type summary struct {
	Title       string `json:"title"`
	Extract     string `json:"extract"`
	Description string `json:"description"`
	Type        string `json:"type"`
	ContentURLs struct {
		Desktop struct {
			Page string `json:"page"`
		} `json:"desktop"`
	} `json:"content_urls"`
}

func (w *Wiki) Find(ctx context.Context, query, lang string) ([]agent.Entry, error) {
	if !langs[lang] {
		return nil, fmt.Errorf("unsupported wikipedia language %q", lang)
	}

	query = strings.TrimSpace(query)
	if query == "" {
		return nil, errors.New("empty query")
	}

	base := "https://" + lang + ".wikipedia.org"

	var found struct {
		Pages []searchPage `json:"pages"`
	}
	if err := w.json(ctx, base+"/w/rest.php/v1/search/page?limit=3&q="+url.QueryEscape(query), &found); err != nil {
		return nil, fmt.Errorf("search wikipedia: %w", err)
	}

	out := make([]agent.Entry, 0, maxResults)

	for _, p := range found.Pages {
		if len(out) == maxResults {
			break
		}

		if err := ctx.Err(); err != nil {
			return nil, err
		}

		if p.Key == "" {
			continue
		}

		if e, ok := w.entry(ctx, base, p); ok {
			out = append(out, e)
		}
	}

	return out, nil
}

func (w *Wiki) entry(ctx context.Context, base string, p searchPage) (agent.Entry, bool) {
	var s summary
	if w.json(ctx, base+"/api/rest_v1/page/summary/"+url.PathEscape(p.Key), &s) != nil {
		return agent.Entry{Title: p.Title, Summary: p.Description}, true
	}

	if s.Type == "disambiguation" {
		return agent.Entry{}, false
	}

	text := strings.TrimSpace(s.Extract)
	if s.Description != "" {
		text = s.Description + ". " + text
	}

	return agent.Entry{Title: s.Title, Summary: clip(text, maxSummary), URL: s.ContentURLs.Desktop.Page}, true
}

func (w *Wiki) json(ctx context.Context, raw string, into any) error {
	f, err := w.get.Get(ctx, raw, jsonOnly)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(f.Data, into); err != nil {
		return fmt.Errorf("decode wikipedia answer: %w", err)
	}

	return nil
}

func clip(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}

	r := []rune(s)

	return string(r[:n-1]) + "…"
}
