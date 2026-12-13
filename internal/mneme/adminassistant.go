package mneme

import (
	"context"
	"time"
	"uuid"

	console "github.com/aretedu/mneme/internal/admin/console/usecase"
	"github.com/aretedu/mneme/internal/assistant"
)

type adminAssistant struct {
	assistant *assistant.Group
}

var _ console.Assistant = adminAssistant{}

func (a adminAssistant) AIUsage(ctx context.Context, userID uuid.UUID, days int) (console.AIUsage, error) {
	report, err := a.assistant.Usage().Report(ctx, userID, days)
	if err != nil {
		return console.AIUsage{}, err
	}

	out := console.AIUsage{
		Days:             make([]console.AIDay, 0, len(report.Days)),
		TodayMicros:      report.Today,
		DailyLimitMicros: report.DailyLimit,
		InputTokens30d:   report.Tokens.Input,
		OutputTokens30d:  report.Tokens.Output,
	}

	for _, day := range report.Days {
		out.Days = append(out.Days, console.AIDay{Day: day.Day.Format(time.DateOnly), SpentMicros: day.Micros})
	}

	return out, nil
}

func (a adminAssistant) AICalls(
	ctx context.Context, userID uuid.UUID, before time.Time, limit int,
) (console.AICalls, error) {
	calls, err := a.assistant.Usage().Calls(ctx, userID, before, limit)
	if err != nil {
		return console.AICalls{}, err
	}

	out := make([]console.AICall, 0, len(calls))
	for _, call := range calls {
		out = append(out, console.AICall{
			ID:           call.ID.String(),
			At:           console.Time(call.At),
			Model:        call.Model,
			Feature:      call.Feature,
			InputTokens:  int64(call.InputTokens),
			OutputTokens: int64(call.OutputTokens),
			Micros:       call.Micros,
		})
	}

	return console.AICalls{Calls: out}, nil
}

func (a adminAssistant) Conversations(ctx context.Context, userID uuid.UUID) (console.Conversations, error) {
	list, err := a.assistant.Concierge().UserConversations(ctx, userID, 0)
	if err != nil {
		return console.Conversations{}, err
	}

	out := make([]console.Conversation, 0, len(list))
	for _, c := range list {
		out = append(out, console.Conversation{
			ID:        c.ID.String(),
			CreatedAt: console.Time(c.CreatedAt),
			UpdatedAt: console.Time(c.UpdatedAt),
			Messages:  int64(c.Messages),
		})
	}

	return console.Conversations{Conversations: out}, nil
}

func (a adminAssistant) ChatMessages(
	ctx context.Context, userID uuid.UUID, conversation *uuid.UUID, before time.Time, limit int,
) (console.ChatMessages, error) {
	list, err := a.assistant.Concierge().UserMessages(ctx, userID, conversation, before, limit)
	if err != nil {
		return console.ChatMessages{}, err
	}

	out := make([]console.ChatMessage, 0, len(list))
	for _, m := range list {
		out = append(out, console.ChatMessage{
			ID:             m.ID.String(),
			ConversationID: m.ConversationID.String(),
			Role:           string(m.Role),
			Text:           m.Text,
			CreatedAt:      console.Time(m.CreatedAt),
			Route:          string(m.Route),
		})
	}

	return console.ChatMessages{Messages: out}, nil
}

func (a adminAssistant) Reports(ctx context.Context, userID uuid.UUID) (console.Reports, error) {
	list, err := a.assistant.Concierge().UserReports(ctx, userID)
	if err != nil {
		return console.Reports{}, err
	}

	out := make([]console.Report, 0, len(list))
	for _, r := range list {
		report := console.Report{
			ID:        r.ID.String(),
			Kind:      string(r.Kind),
			Status:    string(r.Status),
			Title:     r.Title,
			Summary:   r.Summary,
			CreatedAt: console.Time(r.CreatedAt),
		}

		if r.ConversationID != nil {
			report.ConversationID = r.ConversationID.String()
		}

		out = append(out, report)
	}

	return console.Reports{Reports: out}, nil
}

func (a adminAssistant) ResetAIBudget(ctx context.Context, userID uuid.UUID) error {
	return a.assistant.Usage().ResetToday(ctx, userID)
}
