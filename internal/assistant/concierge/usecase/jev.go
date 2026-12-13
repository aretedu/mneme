package usecase

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"
	"uuid"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/aretedu/mneme/internal/assistant/concierge/domain"
	"github.com/aretedu/mneme/internal/assistant/concierge/replies"
)

func (s *Service) shortcut(
	ctx context.Context, userID uuid.UUID, act *ActInput, prev []Turn, v voice,
) (string, string, bool) {
	t := s.settings.Thresholds

	switch act.Route {
	case domain.RouteBusinessBlocked:
		answer, ok := s.helpAnswer(ctx, act, prev, v)
		return answer, "", ok
	case domain.RouteRequest:
		if s.decks == nil {
			return "", "", false
		}

		decks, err := s.decks.ListDecks(ctx, userID)
		if err != nil {
			slog.WarnContext(ctx, "list decks for intent failed", "err", err)
			return "", "", false
		}

		intent, err := s.classifier.Intent(ctx, IntentInput{
			Text: act.Text, Previous: prev, Page: act.Page,
			Decks: decks,
		})
		if err != nil {
			slog.WarnContext(ctx, "intent classification failed", "err", err)
			return "", "", false
		}

		if intent.Confidence < t.IntentMin {
			return "", "", false
		}

		if intent.Deck != nil && (intent.DeckP < t.DeckMin || intent.Named < t.NamedMin) {
			intent.Deck = nil
		}

		act.Intent = &intent
		if intent.Action == domain.IntentListDecks {
			shortcuts.Add(ctx, 1, metric.WithAttributes(attribute.String("mneme.shortcut", "list_decks")))

			if len(decks) == 0 {
				return s.say(v, "done.list_empty", nil), "list_empty", true
			}

			return s.listDecks(decks, v), "", true
		}
	default:
		return "", "", false
	}

	return "", "", false
}

func (s *Service) helpAnswer(ctx context.Context, act *ActInput, prev []Turn, v voice) (string, bool) {
	if s.help == nil || len(s.help.All()) == 0 {
		return "", false
	}

	articles := make([]Article, 0, len(s.help.All()))
	for _, a := range s.help.All() {
		articles = append(articles, Article{ID: a.ID, Title: a.Title, What: a.What, Examples: a.Examples})
	}

	m, err := s.classifier.Help(ctx, HelpInput{Text: act.Text, Previous: prev, Page: act.Page, Articles: articles})
	if err != nil {
		slog.WarnContext(ctx, "help classification failed", "err", err)
		return "", false
	}

	t := s.settings.Thresholds

	a, ok := s.help.Get(m.Article)
	if !ok || m.P < t.HelpMin || m.Fits < t.HelpFitsMin {
		return "", false
	}

	shortcuts.Add(ctx, 1, metric.WithAttributes(attribute.String("mneme.shortcut", "help_"+a.ID)))

	return s.say(v, "help.answer", replies.Vars{"answer": a.Answer}), true
}

func (s *Service) listDecks(decks []DeckRef, v voice) string {
	lines := make([]string, 0, len(decks))
	for i, d := range decks {
		if i == 20 {
			lines = append(lines, "…")
			break
		}

		line := "«" + d.Name + "» — " + replies.CardsAccusative(d.Cards)
		if d.Locked {
			line += " (без ШІ)"
		}

		lines = append(lines, line)
	}

	return s.say(v, "done.list", replies.Vars{"count": replies.Count(len(decks)), "decks": strings.Join(lines, "\n")})
}

func (s *Service) duplicateOf(ctx context.Context, kind domain.ReportKind, w Writeup, now time.Time) *uuid.UUID {
	if kind == domain.ReportFailedTask || s.classifier == nil {
		return nil
	}

	open, err := s.repo.OpenReports(ctx, kind, now.Add(-duplicateWindow), 40)
	if err != nil || len(open) == 0 {
		return nil
	}

	m, err := s.classifier.Duplicate(ctx, DuplicateInput{Title: w.Title, Summary: w.Summary, Candidates: open})
	if err != nil {
		if !errors.Is(err, domain.ErrBusy) {
			slog.WarnContext(ctx, "duplicate check failed", "err", err)
		}

		return nil
	}

	t := s.settings.Thresholds
	if m.Of == nil || m.P < t.DuplicateMin || m.Same < t.SameMin {
		return nil
	}

	return m.Of
}

func (s *Service) chips(kind string) []string {
	if kind == "" {
		return nil
	}

	return s.book.Variants("chips." + kind)
}
