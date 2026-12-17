package usecase

import (
	"context"
	"log/slog"
	"strings"
	"unicode/utf8"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/aretedu/mneme/internal/assistant/concierge/domain"
	"github.com/aretedu/mneme/internal/assistant/concierge/replies"
	"github.com/aretedu/mneme/internal/assistant/textguard"
	"github.com/aretedu/mneme/kit/telemetry"
)

const maxWritten = 600

var gated = telemetry.Counter(instrumentation, "mneme.concierge.gate", "{reply}",
	"Model-written replies checked by the Jev output gate, by outcome")

func (s *Service) vet(ctx context.Context, v voice, facts, evidence []string, reply string, needFacts bool) bool {
	reason := "ok"
	defer func() {
		gated.Add(ctx, 1, metric.WithAttributes(attribute.String("mneme.gate", reason)))
	}()

	if utf8.RuneCountInString(reply) > maxWritten || strings.Contains(reply, "```") {
		reason = "shape"
		return false
	}

	if foreignLinks(reply, v.message) {
		reason = "link"
		return false
	}

	Report(ctx, "check", "Перевіряю відповідь")

	g, err := s.classifier.Gate(ctx, GateInput{Message: v.message, Facts: facts, Evidence: evidence, Reply: reply})
	if err != nil {
		slog.WarnContext(ctx, "reply gate failed", "err", err)
		reason = "error"

		return false
	}

	ok, why := s.settings.Thresholds.Passes(g, needFacts)

	reason = why
	if !ok {
		slog.InfoContext(ctx, "reply gate rejected", "reason", why, "supported", g.Supported, "leaks", g.Leaks, "lures",
			g.Lures, "ukrainian", g.Ukrainian, "on_topic", g.OnTopic, "promises", g.Promises, "friendly", g.Friendly)
		slog.DebugContext(ctx, "rejected reply", "reply", reply, "facts", facts, "evidence", evidence)
	}

	return ok
}

func (s *Service) written(ctx context.Context, v voice, r ActResult) string {
	template := s.facts(r, v)
	if len(r.Reports) > 0 {
		taken := s.say(v.reseed(v.seed+"-report"), reportKey(r.Reports[0].Kind), nil)
		template = strings.TrimSpace(template + " " + taken)
	}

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

	if s.vet(ctx, v, facts, r.Evidence, reply, len(facts) > 0 || len(r.Evidence) > 0) {
		return reply
	}

	if template != "" {
		return template
	}

	return s.say(v, "agent.unsure", nil)
}

func reportKey(kind domain.ReportKind) string {
	switch kind {
	case domain.ReportEdgeCase:
		return "edge.escalated"
	case domain.ReportFeedback:
		return "feedback.taken"
	default:
		return "bug.escalated"
	}
}

func (s *Service) asked(ctx context.Context, v voice, r ActResult) string {
	question := strings.TrimSpace(r.Text)
	if question != "" && s.vet(ctx, v, nil, r.Evidence, question, false) {
		return s.say(v, "agent.question", replies.Vars{"text": question})
	}

	return s.say(v, "clarify.general", nil)
}

var calls = telemetry.Counter(instrumentation, "mneme.concierge.calls", "{call}",
	"Write tool calls checked by the Jev call gate, by outcome")

type CallGate struct {
	Classifier Classifier
	Thresholds domain.Thresholds
}

func (g CallGate) Allow(ctx context.Context, in CallInput) (bool, string) {
	reason := "ok"
	defer func() {
		calls.Add(ctx, 1, metric.WithAttributes(attribute.String("mneme.gate", reason)))
	}()

	v, err := g.Classifier.Call(ctx, in)
	if err != nil {
		slog.WarnContext(ctx, "call gate failed", "err", err)
		reason = "error"

		return false, reason
	}

	ok, why := g.Thresholds.Allows(v, in.Confirmed)

	reason = why
	if !ok {
		slog.InfoContext(ctx, "call gate blocked", "reason", why, "follows", v.Follows, "overreach", v.Overreach,
			"foreign", v.Foreign)
		slog.DebugContext(ctx, "blocked call", "call", in.Call)
	}

	return ok, why
}

func foreignLinks(reply, message string) bool {
	own := map[string]bool{}
	for _, l := range textguard.Links(message) {
		own[l] = true
	}

	for _, l := range textguard.Links(reply) {
		if !own[l] {
			return true
		}
	}

	return false
}

var retries = telemetry.Counter(instrumentation, "mneme.concierge.retries", "{run}",
	"Failed agent runs Jev judged for a stronger model, by outcome")

func failure(r ActResult) string {
	switch {
	case r.Stopped == "token_limit":
		return "Модель не встигла дописати відповідь: забракло місця на довгий набір."
	case r.Stopped == "step_limit":
		return "Модель зробила забагато кроків і не дійшла до результату."
	case len(r.ToolErrors) > 0:
		return "Сервіс mneme повернув помилку: " + strings.Join(r.ToolErrors, "; ")
	}

	return "Модель зупинилась без результату."
}

func (s *Service) retryStronger(ctx context.Context, in ActInput, r ActResult) bool {
	if !s.settings.StrongRetry || in.Strong || len(r.Facts) > 0 || r.Pending != nil || ctx.Err() != nil {
		return false
	}

	if r.Kind != ResultNoProgress && r.Kind != ResultFailed {
		return false
	}

	reason := "no"
	defer func() {
		retries.Add(ctx, 1, metric.WithAttributes(attribute.String("mneme.retry", reason)))
	}()

	p, err := s.classifier.Retry(ctx, RetryInput{Message: in.Text, Failure: failure(r)})
	if err != nil {
		slog.WarnContext(ctx, "retry check failed", "err", err)
		reason = "error"

		return false
	}

	if p < s.settings.Thresholds.RetryMin {
		return false
	}

	reason = "yes"

	return true
}
