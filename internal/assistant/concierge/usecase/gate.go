package usecase

import (
	"context"
	"fmt"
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

const maxWritten = 2000

var gated = telemetry.Counter(instrumentation, "mneme.concierge.gate", "{reply}",
	"Model-written replies checked by the Jev output gate, by outcome")

const (
	rejectedShape  = "shape"
	rejectedLink   = "link"
	rejectedTongue = "language"
	rejectedError  = "error"
)

func (s *Service) vet(
	ctx context.Context, v voice, facts, evidence []string, reply string, needFacts bool,
) (bool, string) {
	reason := "ok"
	defer func() {
		gated.Add(ctx, 1, metric.WithAttributes(attribute.String("mneme.gate", reason)))
	}()

	if n := utf8.RuneCountInString(reply); n > maxWritten || strings.Contains(reply, "```") {
		reason = rejectedShape
		slog.InfoContext(ctx, "reply gate rejected", "reason", reason, "characters", n)

		return false, reason
	}

	if foreignLinks(reply, v.message) {
		reason = rejectedLink
		slog.InfoContext(ctx, "reply gate rejected", "reason", reason)

		return false, reason
	}

	if russianLetters(reply, v.message, facts, evidence) {
		reason = rejectedTongue
		slog.InfoContext(ctx, "reply gate rejected", "reason", reason, "letters", true)

		return false, reason
	}

	Report(ctx, "check", "Перевіряю відповідь")

	g, err := s.classifier.Gate(ctx, GateInput{Message: v.message, Facts: facts, Evidence: evidence, Reply: reply})
	if err != nil {
		slog.WarnContext(ctx, "reply gate failed", "err", err)

		reason = rejectedError

		return false, reason
	}

	ok, why := s.settings.Thresholds.Passes(g, needFacts)

	reason = why
	if !ok {
		harmless := domain.Harmless(why, v.social)
		slog.InfoContext(ctx, "reply gate rejected", "reason", why, "shown", harmless, "supported", g.Supported,
			"leaks", g.Leaks, "lures", g.Lures, "ukrainian", g.Ukrainian, "on_topic", g.OnTopic,
			"promises", g.Promises, "friendly", g.Friendly)
		slog.DebugContext(ctx, "rejected reply", "reply", reply, "facts", facts, "evidence", evidence)

		return harmless, why
	}

	return true, why
}

func (s *Service) approved(
	ctx context.Context, v voice, facts, evidence []string, reply string, needFacts bool,
) (string, bool) {
	ok, why := s.vet(ctx, v, facts, evidence, reply, needFacts)
	if ok {
		return reply, true
	}

	if why == rejectedError || s.actor == nil {
		return "", false
	}

	Report(ctx, "check", "Уточнюю відповідь")

	again, err := s.actor.Rephrase(ctx, RephraseInput{
		Message: v.message, Facts: facts, Evidence: evidence, Reply: reply, Problem: why,
	})
	if err != nil {
		slog.WarnContext(ctx, "rejected reply was not rewritten", "err", err)
		return "", false
	}

	again = plain(again)
	if again == "" {
		return "", false
	}

	ok, _ = s.vet(ctx, v, facts, evidence, again, needFacts)

	return again, ok
}

func (s *Service) written(ctx context.Context, v voice, r ActResult) string {
	template := s.facts(r, v)
	if len(r.Reports) > 0 {
		taken := s.say(v.reseed(v.seed+"-report"), reportKey(r.Reports[0].Kind), nil)
		template = strings.TrimSpace(template + " " + taken)
	}

	reply := plain(r.Text)
	if reply == "" {
		if template != "" {
			return template
		}

		return s.say(v, "agent.unsure", nil)
	}

	facts := append(reportFacts(r.Reports), doneFacts(r.Facts)...)

	needFacts := len(facts) > 0 || len(r.Evidence) > 0
	if text, ok := s.approved(ctx, v, facts, append(v.earlierActions(), r.Evidence...), reply, needFacts); ok {
		return text
	}

	if template != "" {
		return template
	}

	return s.say(v, "agent.unsure", nil)
}

func plain(text string) string {
	return strings.TrimSpace(strings.ReplaceAll(text, "**", ""))
}

func reportFacts(reports []Writeup) []string {
	var out []string

	for _, w := range reports {
		what := "повідомлення про помилку"
		if w.Kind == domain.ReportFeedback {
			what = "побажання"
		}

		out = append(out, fmt.Sprintf("Асистент передав команді mneme %s: «%s».", what, w.Title))
	}

	return out
}

func doneFacts(facts []Fact) []string {
	var out []string

	for _, f := range facts {
		switch f.Kind {
		case FactCreatedDeck:
			out = append(out, fmt.Sprintf("Асистент щойно створив новий набір «%s», карток у ньому: %d.",
				f.Deck, f.Cards))
		case FactAddedCards:
			out = append(out, fmt.Sprintf("Асистент щойно додав у набір «%s» карток: %d.", f.Deck, f.Cards))
		case FactUpdatedCards:
			out = append(out, fmt.Sprintf("Асистент щойно змінив у наборі «%s» карток: %d.", f.Deck, f.Cards))
		case FactDeletedCards:
			out = append(out, fmt.Sprintf("Асистент щойно видалив з набору «%s» карток: %d.", f.Deck, f.Cards))
		case FactDeletedDeck:
			out = append(out, fmt.Sprintf("Асистент щойно видалив набір «%s».", f.Deck))
		case FactCreatedFolder:
			out = append(out, fmt.Sprintf("Асистент щойно створив папку «%s».", f.Folder))
		case FactSplitDeck:
			out = append(out, fmt.Sprintf("Асистент щойно розділив набір «%s» на менші набори (%d), до %d карток у "+
				"кожному.", f.Deck, f.Parts, f.Cards))
		case FactMovedDeck:
			if f.Folder == "" {
				out = append(out, fmt.Sprintf("Асистент щойно вийняв набір «%s» з папки.", f.Deck))
				continue
			}

			out = append(out, fmt.Sprintf("Асистент щойно переніс набір «%s» у папку «%s».", f.Deck, f.Folder))
		}
	}

	return out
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
	if question := plain(r.Text); question != "" {
		if ok, _ := s.vet(ctx, v, nil, r.Evidence, question, false); ok {
			return s.say(v, "agent.question", replies.Vars{"text": question})
		}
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

	ok, why := g.Thresholds.Allows(v, in.Confirmed, in.Fresh)

	reason = why
	if !ok {
		slog.InfoContext(ctx, "call gate blocked", "reason", why, "follows", v.Follows, "overreach", v.Overreach,
			"foreign", v.Foreign)
		slog.DebugContext(ctx, "blocked call", "call", in.Call)
	}

	return ok, why
}

func russianLetters(reply, message string, facts, evidence []string) bool {
	const letters = "ыэъё"

	lower := strings.ToLower(reply)
	if !strings.ContainsAny(lower, letters) {
		return false
	}

	known := strings.ToLower(message + " " + strings.Join(facts, " ") + " " + strings.Join(evidence, " "))

	return !strings.ContainsAny(known, letters)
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

func (s *Service) unhappy(ctx context.Context, scores domain.Scores) bool {
	if !s.settings.StrongRetry || scores.Unhappy < s.settings.Thresholds.UnhappyMin {
		return false
	}

	retries.Add(ctx, 1, metric.WithAttributes(attribute.String("mneme.retry", "unhappy")))

	return true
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
