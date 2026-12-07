package webhook

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/aretedu/mneme-assistant/internal/concierge/domain"
	"github.com/aretedu/mneme-assistant/internal/concierge/usecase"
)

type Format string

const (
	FormatText  Format = "text"
	FormatSlack Format = "slack"
)

type Notifier struct {
	url    string
	format Format
	origin string
	http   *http.Client
}

var _ usecase.Notifier = (*Notifier)(nil)

func New(url string, format Format, origin string, timeout time.Duration) *Notifier {
	return &Notifier{
		url: url, format: format, origin: strings.TrimRight(origin, "/"),
		http: &http.Client{Timeout: timeout, Transport: otelhttp.NewTransport(http.DefaultTransport)},
	}
}

var kinds = map[domain.ReportKind]string{
	domain.ReportUIBug:      "баг інтерфейсу",
	domain.ReportEdgeCase:   "непередбачений випадок",
	domain.ReportFailedTask: "асистент не впорався",
}

func (n *Notifier) Message(r domain.Report) string {
	text := fmt.Sprintf("mneme: нове звернення (%s)", kinds[r.Kind])
	if r.Context.Uncertain {
		text += ", класифікація невпевнена"
	}

	return text + "\n" + n.origin + "/reports?id=" + r.ID.String()
}

func (n *Notifier) Notify(ctx context.Context, r domain.Report) error {
	text := n.Message(r)

	body, contentType := []byte(text), "text/plain; charset=utf-8"
	if n.format == FormatSlack {
		raw, err := json.Marshal(map[string]string{"text": text})
		if err != nil {
			return err
		}

		body, contentType = raw, "application/json"
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, n.url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build webhook request: %w", err)
	}

	req.Header.Set("Content-Type", contentType)

	resp, err := n.http.Do(req)
	if err != nil {
		return fmt.Errorf("call webhook: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("webhook status %d", resp.StatusCode)
	}

	return nil
}
