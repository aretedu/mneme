package usecase

import (
	"context"
	"log/slog"
	"strings"
	"unicode/utf8"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/aretedu/mneme-assistant/internal/concierge/replies"
	"github.com/aretedu/mneme-kit/telemetry"
)

const maxWritten = 600

var gated = telemetry.Counter(instrumentation, "mneme.concierge.gate", "{reply}", "Model-written replies checked by the Jev output gate, by outcome")

func (s *Service) vet(ctx context.Context, v voice, facts, evidence []string, reply string, needFacts bool) bool {
	reason := "ok"
	defer func() {
		gated.Add(ctx, 1, metric.WithAttributes(attribute.String("mneme.gate", reason)))
	}()
	if utf8.RuneCountInString(reply) > maxWritten || strings.Contains(reply, "```") {
		reason = "shape"
		return false
	}
	g, err := s.classifier.Gate(ctx, GateInput{Message: v.message, Facts: facts, Evidence: evidence, Reply: reply})
	if err != nil {
		slog.WarnContext(ctx, "reply gate failed", "err", err)
		reason = "error"
		return false
	}
	ok, why := s.settings.Thresholds.Passes(g, needFacts)
	reason = why
	if !ok {
		slog.InfoContext(ctx, "reply gate rejected", "reason", why, "supported", g.Supported, "leaks", g.Leaks, "ukrainian", g.Ukrainian, "on_topic", g.OnTopic, "promises", g.Promises, "friendly", g.Friendly)
		slog.DebugContext(ctx, "rejected reply", "reply", reply, "facts", facts, "evidence", evidence)
	}
	return ok
}

func (s *Service) written(ctx context.Context, v voice, r ActResult) string {
	template := s.facts(r, v)
	reply := strings.TrimSpace(r.Text)
	if reply == "" {
		if template != "" {
			return template
		}
		return s.say(v, "agent.unsure", nil)
	}
	var facts []string
	if template != "" {
		facts = []string{template}
	}
	if s.vet(ctx, v, facts, r.Evidence, reply, true) {
		return reply
	}
	if template != "" {
		return template
	}
	return s.say(v, "agent.unsure", nil)
}

func (s *Service) asked(ctx context.Context, v voice, r ActResult) string {
	question := strings.TrimSpace(r.Text)
	if question != "" && s.vet(ctx, v, nil, r.Evidence, question, false) {
		return s.say(v, "agent.question", replies.Vars{"text": question})
	}
	return s.say(v, "clarify.general", nil)
}
