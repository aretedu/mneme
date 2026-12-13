package app

import (
	"context"
	"time"
	"uuid"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	conciergeusecase "github.com/aretedu/mneme-assistant/internal/concierge/usecase"
	usageusecase "github.com/aretedu/mneme-assistant/internal/usage/usecase"
	assistantv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/assistant/v1"
)

type adminServer struct {
	assistantv1.UnimplementedAdminServiceServer

	concierge *conciergeusecase.Service
	usage     *usageusecase.Service
}

func (s adminServer) GetAiUsage(
	ctx context.Context, req *assistantv1.GetAiUsageRequest,
) (*assistantv1.GetAiUsageResponse, error) {
	userID, err := parseUserID(req.GetUserId())
	if err != nil {
		return nil, err
	}

	report, err := s.usage.Report(ctx, userID, int(req.GetDays()))
	if err != nil {
		return nil, err
	}

	resp := &assistantv1.GetAiUsageResponse{
		Days:             make([]*assistantv1.AiDay, 0, len(report.Days)),
		TodayMicros:      report.Today,
		DailyLimitMicros: report.DailyLimit,
		InputTokens_30D:  report.Tokens.Input,
		OutputTokens_30D: report.Tokens.Output,
	}

	for _, day := range report.Days {
		resp.Days = append(resp.Days, &assistantv1.AiDay{Day: day.Day.Format(time.DateOnly), SpentMicros: day.Micros})
	}

	return resp, nil
}

func (s adminServer) ListAiCalls(
	ctx context.Context, req *assistantv1.ListAiCallsRequest,
) (*assistantv1.ListAiCallsResponse, error) {
	userID, err := parseUserID(req.GetUserId())
	if err != nil {
		return nil, err
	}

	calls, err := s.usage.Calls(ctx, userID, optionalBefore(req.GetBefore()), int(req.GetLimit()))
	if err != nil {
		return nil, err
	}

	out := make([]*assistantv1.AiCall, 0, len(calls))
	for _, call := range calls {
		out = append(out, &assistantv1.AiCall{
			Id:           call.ID.String(),
			At:           timestamppb.New(call.At),
			Model:        call.Model,
			Feature:      call.Feature,
			InputTokens:  int64(call.InputTokens),
			OutputTokens: int64(call.OutputTokens),
			Micros:       call.Micros,
		})
	}

	return &assistantv1.ListAiCallsResponse{Calls: out}, nil
}

func (s adminServer) ListConversations(
	ctx context.Context, req *assistantv1.ListConversationsRequest,
) (*assistantv1.ListConversationsResponse, error) {
	userID, err := parseUserID(req.GetUserId())
	if err != nil {
		return nil, err
	}

	list, err := s.concierge.UserConversations(ctx, userID, int(req.GetLimit()))
	if err != nil {
		return nil, err
	}

	out := make([]*assistantv1.Conversation, 0, len(list))
	for _, c := range list {
		out = append(out, &assistantv1.Conversation{
			Id:        c.ID.String(),
			CreatedAt: timestamppb.New(c.CreatedAt),
			UpdatedAt: timestamppb.New(c.UpdatedAt),
			Messages:  int64(c.Messages),
		})
	}

	return &assistantv1.ListConversationsResponse{Conversations: out}, nil
}

func (s adminServer) ListChatMessages(
	ctx context.Context, req *assistantv1.ListChatMessagesRequest,
) (*assistantv1.ListChatMessagesResponse, error) {
	userID, err := parseUserID(req.GetUserId())
	if err != nil {
		return nil, err
	}

	var conversation *uuid.UUID

	if raw := req.GetConversationId(); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			return nil, status.Errorf(codes.InvalidArgument, "invalid conversation id %q", raw)
		}

		conversation = &id
	}

	list, err := s.concierge.UserMessages(ctx, userID, conversation, optionalBefore(req.GetBefore()),
		int(req.GetLimit()))
	if err != nil {
		return nil, err
	}

	out := make([]*assistantv1.ChatMessage, 0, len(list))
	for _, m := range list {
		out = append(out, &assistantv1.ChatMessage{
			Id:             m.ID.String(),
			ConversationId: m.ConversationID.String(),
			Role:           string(m.Role),
			Text:           m.Text,
			CreatedAt:      timestamppb.New(m.CreatedAt),
			Route:          string(m.Route),
		})
	}

	return &assistantv1.ListChatMessagesResponse{Messages: out}, nil
}

func (s adminServer) ListReports(
	ctx context.Context, req *assistantv1.ListReportsRequest,
) (*assistantv1.ListReportsResponse, error) {
	userID, err := parseUserID(req.GetUserId())
	if err != nil {
		return nil, err
	}

	list, err := s.concierge.UserReports(ctx, userID)
	if err != nil {
		return nil, err
	}

	out := make([]*assistantv1.Report, 0, len(list))
	for _, r := range list {
		report := &assistantv1.Report{
			Id:        r.ID.String(),
			Kind:      string(r.Kind),
			Status:    string(r.Status),
			Title:     r.Title,
			Summary:   r.Summary,
			CreatedAt: timestamppb.New(r.CreatedAt),
		}

		if r.ConversationID != nil {
			report.ConversationId = r.ConversationID.String()
		}

		out = append(out, report)
	}

	return &assistantv1.ListReportsResponse{Reports: out}, nil
}

func (s adminServer) ResetAiBudget(
	ctx context.Context, req *assistantv1.ResetAiBudgetRequest,
) (*assistantv1.ResetAiBudgetResponse, error) {
	userID, err := parseUserID(req.GetUserId())
	if err != nil {
		return nil, err
	}

	if err := s.usage.ResetToday(ctx, userID); err != nil {
		return nil, err
	}

	return &assistantv1.ResetAiBudgetResponse{}, nil
}

func parseUserID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil() {
		return uuid.UUID{}, status.Errorf(codes.InvalidArgument, "invalid user id %q", raw)
	}

	return id, nil
}

func optionalBefore(ts *timestamppb.Timestamp) time.Time {
	if ts == nil {
		return time.Time{}
	}

	return ts.AsTime()
}
