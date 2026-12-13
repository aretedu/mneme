package usecase

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"github.com/aretedu/mneme/kit/audit"
)

const (
	minReason = 3
	maxReason = 500
)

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
	Response  any
}

type plan struct {
	service string
	payload map[string]any
	run     func(ctx context.Context) (any, error)
}

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalid, fmt.Sprintf(format, args...))
}

func requireID(raw, what string) (uuid.UUID, error) {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil || id == uuid.Nil() {
		return uuid.UUID{}, invalid("%s must be a uuid", what)
	}

	return id, nil
}

var done = struct{}{}

func noResult(err error) (any, error) {
	if err != nil {
		return nil, err
	}

	return done, nil
}

func result[T any](value T, err error) (any, error) {
	if err != nil {
		return nil, err
	}

	return value, nil
}

func (s *Service) plan(adminID, userID uuid.UUID, in ActionInput, now time.Time) (plan, error) {
	switch in.Action {
	case ActionBlock:
		if adminID == userID {
			return plan{}, invalid("you cannot block yourself")
		}

		return plan{service: ServiceUsers, run: func(ctx context.Context) (any, error) {
			return result(s.sources.Users.BlockAccount(ctx, userID, in.Reason))
		}}, nil
	case ActionUnblock:
		return plan{service: ServiceUsers, run: func(ctx context.Context) (any, error) {
			return noResult(s.sources.Users.UnblockAccount(ctx, userID))
		}}, nil
	case ActionRevokeSession:
		session := strings.TrimSpace(in.SessionID)
		if session == "" || len(session) > 64 {
			return plan{}, invalid("session id is required")
		}

		return plan{
			service: ServiceUsers, payload: map[string]any{"sessionId": session},
			run: func(ctx context.Context) (any, error) {
				return noResult(s.sources.Users.RevokeSession(ctx, userID, session))
			},
		}, nil
	case ActionRevokeSessions:
		return plan{service: ServiceUsers, run: func(ctx context.Context) (any, error) {
			return result(s.sources.Users.RevokeAllSessions(ctx, userID))
		}}, nil
	case ActionRevokeToken:
		token, err := requireID(in.TokenID, "token id")
		if err != nil {
			return plan{}, err
		}

		return plan{
			service: ServiceUsers, payload: map[string]any{"tokenId": token.String()},
			run: func(ctx context.Context) (any, error) {
				return noResult(s.sources.Users.RevokeAgentToken(ctx, userID, token))
			},
		}, nil
	case ActionDeleteAccount:
		if adminID == userID {
			return plan{}, invalid("you cannot delete yourself")
		}

		if strings.TrimSpace(in.Confirm) != userID.String() {
			return plan{}, invalid("type the user id to confirm the deletion")
		}

		return plan{service: ServiceUsers, run: func(ctx context.Context) (any, error) {
			return noResult(s.sources.Users.DeleteAccount(ctx, userID))
		}}, nil
	case ActionUnpublishDeck, ActionDeleteDeck:
		return s.deckPlan(userID, in)
	case ActionSetQuota:
		if !in.ClearQuota && in.QuotaBytes <= 0 {
			return plan{}, invalid("quota must be positive")
		}

		return plan{
			service: ServiceDrive, payload: map[string]any{"quotaBytes": in.QuotaBytes, "clear": in.ClearQuota},
			run: func(ctx context.Context) (any, error) {
				var quota *int64
				if !in.ClearQuota {
					quota = &in.QuotaBytes
				}

				return noResult(s.sources.Drive.SetQuotaOverride(ctx, userID, quota))
			},
		}, nil
	case ActionDeleteFile:
		file, err := requireID(in.FileID, "file id")
		if err != nil {
			return plan{}, err
		}

		return plan{
			service: ServiceDrive, payload: map[string]any{"fileId": file.String()},
			run: func(ctx context.Context) (any, error) {
				return noResult(s.sources.Drive.DeleteFile(ctx, userID, file))
			},
		}, nil
	case ActionGrantPlan, ActionCancelSubscription, ActionEndSubscription:
		return s.billingPlan(userID, in, now)
	case ActionResetAIBudget:
		return plan{service: ServiceAssistant, run: func(ctx context.Context) (any, error) {
			return noResult(s.sources.Assistant.ResetAIBudget(ctx, userID))
		}}, nil
	}

	return plan{}, invalid("unknown action %q", in.Action)
}

func (s *Service) deckPlan(userID uuid.UUID, in ActionInput) (plan, error) {
	deck, err := requireID(in.DeckID, "deck id")
	if err != nil {
		return plan{}, err
	}

	payload := map[string]any{"deckId": deck.String()}

	if in.Action == ActionUnpublishDeck {
		return plan{service: ServiceCards, payload: payload, run: func(ctx context.Context) (any, error) {
			return noResult(s.sources.Cards.UnpublishDeck(ctx, userID, deck))
		}}, nil
	}

	return plan{service: ServiceCards, payload: payload, run: func(ctx context.Context) (any, error) {
		return noResult(s.sources.Cards.RemoveDeck(ctx, userID, deck))
	}}, nil
}

func (s *Service) billingPlan(userID uuid.UUID, in ActionInput, now time.Time) (plan, error) {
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
			run: func(ctx context.Context) (any, error) {
				return noResult(s.sources.Billing.GrantPlan(ctx, userID, in.Plan, in.Until))
			},
		}, nil
	case ActionCancelSubscription:
		return plan{service: ServiceBilling, run: func(ctx context.Context) (any, error) {
			return noResult(s.sources.Billing.CancelSubscription(ctx, userID))
		}}, nil
	default:
		return plan{service: ServiceBilling, run: func(ctx context.Context) (any, error) {
			return noResult(s.sources.Billing.EndSubscriptionNow(ctx, userID))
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

	callCtx, cancel := context.WithTimeout(audit.AsAdmin(ctx, adminID), callTimeout)
	defer cancel()

	resp, err := p.run(callCtx)
	s.journal.Finish(ctx, journalID, err)

	if err != nil {
		if known(err) {
			return ActionResult{}, err
		}

		return ActionResult{}, fmt.Errorf("%w: %s", ErrUnavailable, p.service)
	}

	return ActionResult{JournalID: journalID, Response: resp}, nil
}

func (s *Service) targetName(ctx context.Context, adminID, userID uuid.UUID) (string, error) {
	callCtx, cancel := context.WithTimeout(audit.AsAdmin(ctx, adminID), callTimeout)
	defer cancel()

	account, err := s.sources.Users.GetAccount(callCtx, userID)
	if err == nil {
		return account.DisplayName, nil
	}

	if known(err) {
		return "", err
	}

	return "", nil
}
