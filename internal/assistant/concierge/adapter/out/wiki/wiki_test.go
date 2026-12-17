package wiki_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/assistant/concierge/adapter/out/agent"
	"github.com/aretedu/mneme/internal/assistant/concierge/adapter/out/wiki"
	"github.com/aretedu/mneme/kit/fetch"
)

type fakeGetter struct {
	pages map[string]string
	asked []string
}

func (f *fakeGetter) Get(_ context.Context, raw string, allowed func(string) bool) (fetch.File, error) {
	f.asked = append(f.asked, raw)

	if !allowed("application/json; charset=utf-8") || allowed("text/html") {
		return fetch.File{}, errors.New("wrong content filter")
	}

	for prefix, body := range f.pages {
		if strings.HasPrefix(raw, prefix) {
			return fetch.File{Data: []byte(body), ContentType: "application/json"}, nil
		}
	}

	return fetch.File{}, fetch.ErrUnreached
}

func TestFindReadsSummariesAndSkipsDisambiguation(t *testing.T) {
	g := &fakeGetter{pages: map[string]string{
		"https://uk.wikipedia.org/w/rest.php/v1/search/page?limit=3&q=%D0%97%D0%B0%D0%BB%D1%83%D0%B6%D0%BD%D0%B8%D0%B9": `{"pages":[` +
			`{"key":"Валерій_Залужний","title":"Валерій Залужний"},{"key":"Залужний","title":"Залужний"},` +
			`{"key":"Без_опису","title":"Без опису","description":"стаття"}]}`,
		"https://uk.wikipedia.org/api/rest_v1/page/summary/%D0%92%D0%B0%D0%BB%D0%B5%D1%80%D1%96%D0%B9_": `{"title":"Валерій Залужний",` +
			`"description":"український воєначальник","extract":"Генерал.","type":"standard",` +
			`"content_urls":{"desktop":{"page":"https://uk.wikipedia.org/wiki/x"}}}`,
		"https://uk.wikipedia.org/api/rest_v1/page/summary/%D0%97%D0%B0%D0%BB%D1%83%D0%B6%D0%BD%D0%B8%D0%B9": `{"title":"Залужний",` +
			`"type":"disambiguation"}`,
	}}

	got, err := wiki.New(g).Find(context.Background(), "Залужний", "uk")
	require.NoError(t, err)
	require.Equal(t, []agent.Entry{
		{Title: "Валерій Залужний", Summary: "український воєначальник. Генерал.", URL: "https://uk.wikipedia.org/wiki/x"},
		{Title: "Без опису", Summary: "стаття"},
	}, got)
}

func TestFindRejectsOtherLanguagesAndEmptyQueries(t *testing.T) {
	w := wiki.New(&fakeGetter{})

	_, err := w.Find(context.Background(), "x", "ru")
	require.Error(t, err)

	_, err = w.Find(context.Background(), "  ", "en")
	require.Error(t, err)
}

func TestFailedSearchIsAnError(t *testing.T) {
	_, err := wiki.New(&fakeGetter{}).Find(context.Background(), "x", "en")
	require.ErrorIs(t, err, fetch.ErrUnreached)
}
