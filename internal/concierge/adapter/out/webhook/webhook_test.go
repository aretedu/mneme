package webhook_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-assistant/internal/concierge/adapter/out/webhook"
	"github.com/aretedu/mneme-assistant/internal/concierge/domain"
)

func TestNotifySendsNoUserText(t *testing.T) {
	var got []string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got = append(got, r.Header.Get("Content-Type")+"|"+string(body))
	}))
	defer srv.Close()
	r := domain.Report{ID: uuid.NewV7(), Kind: domain.ReportUIBug, Title: "секретний текст", Summary: "особисте", Context: domain.ReportContext{Uncertain: true}}

	require.NoError(t, webhook.New(srv.URL, webhook.FormatText, "https://mneme.example/", time.Second).Notify(context.Background(), r))
	require.NoError(t, webhook.New(srv.URL, webhook.FormatSlack, "https://mneme.example", time.Second).Notify(context.Background(), r))

	require.Contains(t, got[0], "text/plain")
	require.Contains(t, got[0], "https://mneme.example/reports?id="+r.ID.String())
	require.Contains(t, got[0], "невпевнена")
	require.Contains(t, got[1], "application/json")

	for _, g := range got {
		require.NotContains(t, g, "секретний")
		require.NotContains(t, g, "особисте")
	}
}

func TestNotifyReportsFailures(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadGateway) }))
	defer srv.Close()
	err := webhook.New(srv.URL, webhook.FormatText, "https://x", time.Second).Notify(context.Background(), domain.Report{ID: uuid.NewV7()})
	require.Error(t, err)
}
