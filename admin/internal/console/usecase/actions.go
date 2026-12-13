package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	assistantv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/assistant/v1"
	billingv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/billing/v1"
	cardsv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/cards/v1"
	drivev1 "github.com/aretedu/mneme-contracts/gen/go/mneme/drive/v1"
	usersv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/users/v1"
)

const (
	minReason = 3
	maxReason = 500
)

var ErrUnavailable = errors.New("service unavailable")

type Action string

const (
	ActionBlock              Action = "block"
	ActionUnblock            Action = "unblock"
	ActionRevokeSession      Action = "revoke_session"
	ActionRevokeSessions     Action = "revoke_sessions"
	ActionRevokeToken        Action = "revoke_token"
	ActionDeleteAccount      Action = "delete_account"
	ActionUnpublishDeck      Action = "unpublish_deck"
	ActionDeleteDeck         Action = "delete_deck"
	ActionSetQuota           Action = "set_quota"
	ActionDeleteFile         Action = "delete_file"
	ActionGrantPlan          Action = "grant_plan"
	ActionCancelSubscription Action = "cancel_subscription"
	ActionEndSubscription    Action = "end_subscription"
	ActionResetAIBudget      Action = "reset_ai_budget"
)

type ActionInput struct {
	Action     Action
	Reason     string
	Confirm    string
	SessionID  string
	TokenID    string
	DeckID     string
	FileID     string
	Plan       string
	Until      time.Time
	QuotaBytes int64
	ClearQuota bool
}

type ActionResult struct {
	JournalID uuid.UUID
	Response  proto.Message
}

type plan struct {
	service string
	payload map[string]any
	run     func(ctx context.Context) (proto.Message, error)
}

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalid, fmt.Sprintf(format, args...))
}

func requireID(raw, what string) (string, error) {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil || id == uuid.Nil() {
		return "", invalid("%s must be a uuid", what)
	}

	return id.String(), nil
}

func (s *Service) plan(adminID, userID uuid.UUID, in ActionInput, now time.Time) (plan, error) {
	id := userID.String()

	switch in.Action {
	case ActionBlock:
		if adminID == userID {
			return plan{}, invalid("you cannot block yourself")
		}

		return plan{service: ServiceUsers, run: func(ctx context.Context) (proto.Message, error) {
			return s.clients.Users.BlockAccount(ctx, &usersv1.BlockAccountRequest{UserId: id, Reason: in.Reason})
		}}, nil
	case ActionUnblock:
		return plan{service: ServiceUsers, run: func(ctx context.Context) (proto.Message, error) {
			return s.clients.Users.UnblockAccount(ctx, &usersv1.UnblockAccountRequest{UserId: id})
		}}, nil
	case ActionRevokeSession:
		session := strings.TrimSpace(in.SessionID)
		if session == "" || len(session) > 64 {
			return plan{}, invalid("session id is required")
		}

		return plan{
			service: ServiceUsers, payload: map[string]any{"sessionId": session},
			run: func(ctx context.Context) (proto.Message, error) {
				return s.clients.Users.RevokeSession(ctx, &usersv1.RevokeSessionRequest{UserId: id, SessionId: session})
			},
		}, nil
	case ActionRevokeSessions:
		return plan{service: ServiceUsers, run: func(ctx context.Context) (proto.Message, error) {
			return s.clients.Users.RevokeAllSessions(ctx, &usersv1.RevokeAllSessionsRequest{UserId: id})
		}}, nil
	case ActionRevokeToken:
		token, err := requireID(in.TokenID, "token id")
		if err != nil {
			return plan{}, err
		}

		return plan{
			service: ServiceUsers, payload: map[string]any{"tokenId": token},
			run: func(ctx context.Context) (proto.Message, error) {
				return s.clients.Users.RevokeAgentToken(ctx, &usersv1.RevokeAgentTokenRequest{
					UserId: id, TokenId: token,
				})
			},
		}, nil
	case ActionDeleteAccount:
		if adminID == userID {
			return plan{}, invalid("you cannot delete yourself")
		}

		if strings.TrimSpace(in.Confirm) != id {
			return plan{}, invalid("type the user id to confirm the deletion")
		}

		return plan{service: ServiceUsers, run: func(ctx context.Context) (proto.Message, error) {
			return s.clients.Users.DeleteAccount(ctx, &usersv1.DeleteAccountRequest{UserId: id})
		}}, nil
	case ActionUnpublishDeck, ActionDeleteDeck:
		return s.deckPlan(id, in)
	case ActionSetQuota:
		if !in.ClearQuota && in.QuotaBytes <= 0 {
			return plan{}, invalid("quota must be positive")
		}

		return plan{
			service: ServiceDrive, payload: map[string]any{"quotaBytes": in.QuotaBytes, "clear": in.ClearQuota},
			run: func(ctx context.Context) (proto.Message, error) {
				return s.clients.Drive.SetQuotaOverride(ctx, &drivev1.SetQuotaOverrideRequest{
					UserId: id, Clear: in.ClearQuota, QuotaBytes: in.QuotaBytes,
				})
			},
		}, nil
	case ActionDeleteFile:
		file, err := requireID(in.FileID, "file id")
		if err != nil {
			return plan{}, err
		}

		return plan{
			service: ServiceDrive, payload: map[string]any{"fileId": file},
			run: func(ctx context.Context) (proto.Message, error) {
				return s.clients.Drive.DeleteStoredFile(ctx, &drivev1.DeleteStoredFileRequest{UserId: id, FileId: file})
			},
		}, nil
	case ActionGrantPlan, ActionCancelSubscription, ActionEndSubscription:
		return s.billingPlan(id, in, now)
	case ActionResetAIBudget:
		return plan{service: ServiceAssistant, run: func(ctx context.Context) (proto.Message, error) {
			return s.clients.Assistant.ResetAiBudget(ctx, &assistantv1.ResetAiBudgetRequest{UserId: id})
		}}, nil
	}

	return plan{}, invalid("unknown action %q", in.Action)
}

func (s *Service) deckPlan(id string, in ActionInput) (plan, error) {
	deck, err := requireID(in.DeckID, "deck id")
	if err != nil {
		return plan{}, err
	}

	payload := map[string]any{"deckId": deck}

	if in.Action == ActionUnpublishDeck {
		return plan{service: ServiceCards, payload: payload, run: func(ctx context.Context) (proto.Message, error) {
			return s.clients.Cards.UnpublishDeck(ctx, &cardsv1.UnpublishDeckRequest{UserId: id, DeckId: deck})
		}}, nil
	}

	return plan{service: ServiceCards, payload: payload, run: func(ctx context.Context) (proto.Message, error) {
		return s.clients.Cards.RemoveDeck(ctx, &cardsv1.RemoveDeckRequest{UserId: id, DeckId: deck})
	}}, nil
}

func (s *Service) billingPlan(id string, in ActionInput, now time.Time) (plan, error) {
	switch in.Action {
	case ActionGrantPlan:
		if in.Plan != "plus" && in.Plan != "pro" {
			return plan{}, invalid("plan must be plus or pro")
		}

		if !in.Until.After(now) {
			return plan{}, invalid("the grant must end in the future")
		}

		return plan{
			service: ServiceBilling,
			payload: map[string]any{"plan": in.Plan, "until": in.Until.UTC().Format(time.RFC3339)},
			run: func(ctx context.Context) (proto.Message, error) {
				return s.clients.Billing.GrantPlan(ctx, &billingv1.GrantPlanRequest{
					UserId: id, Plan: in.Plan, Until: timestamppb.New(in.Until),
				})
			},
		}, nil
	case ActionCancelSubscription:
		return plan{service: ServiceBilling, run: func(ctx context.Context) (proto.Message, error) {
			return s.clients.Billing.CancelSubscription(ctx, &billingv1.CancelSubscriptionRequest{UserId: id})
		}}, nil
	default:
		return plan{service: ServiceBilling, run: func(ctx context.Context) (proto.Message, error) {
			return s.clients.Billing.EndSubscriptionNow(ctx, &billingv1.EndSubscriptionNowRequest{UserId: id})
		}}, nil
	}
}

func cleanReason(raw string) (string, error) {
	reason := strings.Join(strings.Fields(raw), " ")

	n := utf8.RuneCountInString(reason)
	if n < minReason || n > maxReason {
		return "", invalid("reason must be %d to %d characters", minReason, maxReason)
	}

	return reason, nil
}

func (s *Service) Act(ctx context.Context, adminID, userID uuid.UUID, in ActionInput) (ActionResult, error) {
	reason, err := cleanReason(in.Reason)
	if err != nil {
		return ActionResult{}, err
	}

	in.Reason = reason

	p, err := s.plan(adminID, userID, in, time.Now())
	if err != nil {
		return ActionResult{}, err
	}

	name, err := s.targetName(ctx, adminID, userID)
	if err != nil {
		return ActionResult{}, err
	}

	journalID, err := s.journal.Begin(ctx, JournalEntry{
		AdminID: adminID, Target: userID, TargetName: name, Action: string(in.Action), Reason: reason,
		Payload: p.payload,
	})
	if err != nil {
		return ActionResult{}, fmt.Errorf("record admin action: %w", err)
	}

	callCtx, cancel := context.WithTimeout(s.outgoing(ctx, adminID), s.timeout(p.service))
	defer cancel()

	resp, err := p.run(callCtx)
	s.journal.Finish(ctx, journalID, err)

	if err != nil {
		if unavailable(err) {
			return ActionResult{}, fmt.Errorf("%w: %s", ErrUnavailable, p.service)
		}

		return ActionResult{}, translate(err)
	}

	return ActionResult{JournalID: journalID, Response: resp}, nil
}

func (s *Service) targetName(ctx context.Context, adminID, userID uuid.UUID) (string, error) {
	callCtx, cancel := context.WithTimeout(s.outgoing(ctx, adminID), s.timeout(ServiceUsers))
	defer cancel()

	resp, err := s.clients.Users.GetAccount(callCtx, &usersv1.GetAccountRequest{UserId: userID.String()})
	if err == nil {
		return resp.GetAccount().GetDisplayName(), nil
	}

	if unavailable(err) {
		return "", nil
	}

	return "", translate(err)
}
