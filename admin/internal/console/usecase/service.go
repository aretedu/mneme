package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"
	"uuid"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	assistantv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/assistant/v1"
	billingv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/billing/v1"
	cardsv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/cards/v1"
	drivev1 "github.com/aretedu/mneme-contracts/gen/go/mneme/drive/v1"
	usersv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/users/v1"
	"github.com/aretedu/mneme-kit/audit"
)

const (
	defaultTimeout = 10 * time.Second
	defaultPage    = 50
	maxPage        = 200
	aiDays         = 30
)

var (
	ErrNotFound = errors.New("not found")
	ErrInvalid  = errors.New("invalid request")
)

type Settings struct {
	Timeouts map[string]time.Duration
}

type Service struct {
	clients  Clients
	journal  Journal
	settings Settings
}

func NewService(clients Clients, journal Journal, settings Settings) *Service {
	return &Service{clients: clients, journal: journal, settings: settings}
}

type Part struct {
	Name    string
	Message proto.Message
}

type Result struct {
	Parts       []Part
	Unavailable []string
}

func (r Result) Get(name string) proto.Message {
	for _, p := range r.Parts {
		if p.Name == name {
			return p.Message
		}
	}

	return nil
}

type fetch struct {
	name    string
	service string
	call    func(ctx context.Context) (proto.Message, error)
}

func (s *Service) timeout(service string) time.Duration {
	if t, ok := s.settings.Timeouts[service]; ok && t > 0 {
		return t
	}

	return defaultTimeout
}

func (s *Service) outgoing(ctx context.Context, adminID uuid.UUID) context.Context {
	return audit.OutgoingAdmin(ctx, adminID)
}

func (s *Service) gather(ctx context.Context, adminID uuid.UUID, fetches ...fetch) (Result, error) {
	ctx = s.outgoing(ctx, adminID)
	parts := make([]Part, len(fetches))
	errs := make([]error, len(fetches))

	var wg sync.WaitGroup

	for i, f := range fetches {
		wg.Go(func() {
			callCtx, cancel := context.WithTimeout(ctx, s.timeout(f.service))
			defer cancel()

			msg, err := f.call(callCtx)
			parts[i], errs[i] = Part{Name: f.name, Message: msg}, err
		})
	}

	wg.Wait()

	out := Result{Parts: make([]Part, 0, len(fetches))}

	for i, err := range errs {
		switch {
		case err == nil:
			out.Parts = append(out.Parts, parts[i])
		case unavailable(err):
			slog.WarnContext(ctx, "admin part unavailable", "part", fetches[i].name, "err", err)

			if !slices.Contains(out.Unavailable, fetches[i].service) {
				out.Unavailable = append(out.Unavailable, fetches[i].service)
			}
		default:
			return Result{}, translate(err)
		}
	}

	return out, nil
}

func unavailable(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}

	switch status.Code(err) {
	case codes.Unavailable, codes.DeadlineExceeded, codes.Unimplemented, codes.ResourceExhausted, codes.Internal,
		codes.Unknown:
		return true
	case codes.OK, codes.Canceled, codes.InvalidArgument, codes.NotFound, codes.AlreadyExists,
		codes.PermissionDenied, codes.FailedPrecondition, codes.Aborted, codes.OutOfRange, codes.DataLoss,
		codes.Unauthenticated:
	}

	return false
}

type StatusError struct {
	Code    codes.Code
	Message string
}

func (e *StatusError) Error() string {
	return e.Message
}

func translate(err error) error {
	st, ok := status.FromError(err)
	if !ok {
		return err
	}

	switch st.Code() {
	case codes.NotFound:
		return fmt.Errorf("%w: %s", ErrNotFound, st.Message())
	case codes.InvalidArgument:
		return fmt.Errorf("%w: %s", ErrInvalid, st.Message())
	case codes.FailedPrecondition, codes.Aborted, codes.AlreadyExists, codes.OutOfRange:
		return &StatusError{Code: st.Code(), Message: st.Message()}
	case codes.OK, codes.Canceled, codes.Unknown, codes.DeadlineExceeded, codes.PermissionDenied,
		codes.ResourceExhausted, codes.Unimplemented, codes.Internal, codes.Unavailable, codes.DataLoss,
		codes.Unauthenticated:
	}

	return err
}

type Page struct {
	Query  string
	Limit  int
	Offset int
}

func pageLimit(limit int) int {
	if limit <= 0 {
		return defaultPage
	}

	return min(limit, maxPage)
}

func (s *Service) Users(ctx context.Context, adminID uuid.UUID, page Page) (Result, error) {
	accounts, err := s.gather(ctx, adminID, fetch{
		name: "accounts", service: ServiceUsers,
		call: func(ctx context.Context) (proto.Message, error) {
			return s.clients.Users.ListAccounts(ctx, &usersv1.ListAccountsRequest{
				Query: page.Query, Limit: int32(pageLimit(page.Limit)), Offset: int32(max(page.Offset, 0)),
			})
		},
	})
	if err != nil {
		return Result{}, err
	}

	list, ok := accounts.Get("accounts").(*usersv1.ListAccountsResponse)
	if !ok {
		return accounts, nil
	}

	ids := make([]string, 0, len(list.GetAccounts()))
	for _, account := range list.GetAccounts() {
		ids = append(ids, account.GetId())
	}

	if len(ids) == 0 {
		return accounts, nil
	}

	plans, err := s.gather(ctx, adminID, fetch{
		name: "plans", service: ServiceBilling,
		call: func(ctx context.Context) (proto.Message, error) {
			return s.clients.Billing.BatchGetPlans(ctx, &billingv1.BatchGetPlansRequest{UserIds: ids})
		},
	})
	if err != nil {
		return Result{}, err
	}

	accounts.Parts = append(accounts.Parts, plans.Parts...)
	accounts.Unavailable = append(accounts.Unavailable, plans.Unavailable...)

	return accounts, nil
}

func (s *Service) Overview(ctx context.Context, adminID, userID uuid.UUID) (Result, error) {
	id := userID.String()
	s.journal.View(ctx, adminID, userID, "overview")

	return s.gather(ctx, adminID,
		fetch{name: "account", service: ServiceUsers, call: func(ctx context.Context) (proto.Message, error) {
			resp, err := s.clients.Users.GetAccount(ctx, &usersv1.GetAccountRequest{UserId: id})
			return resp.GetAccount(), err
		}},
		fetch{name: "library", service: ServiceCards, call: func(ctx context.Context) (proto.Message, error) {
			return s.clients.Cards.GetLibrarySummary(ctx, &cardsv1.GetLibrarySummaryRequest{UserId: id})
		}},
		fetch{name: "storage", service: ServiceDrive, call: func(ctx context.Context) (proto.Message, error) {
			return s.clients.Drive.GetStorage(ctx, &drivev1.GetStorageRequest{UserId: id})
		}},
		fetch{name: "billing", service: ServiceBilling, call: func(ctx context.Context) (proto.Message, error) {
			return s.clients.Billing.GetBillingAccount(ctx, &billingv1.GetBillingAccountRequest{UserId: id})
		}},
		fetch{name: "ai", service: ServiceAssistant, call: func(ctx context.Context) (proto.Message, error) {
			return s.clients.Assistant.GetAiUsage(ctx, &assistantv1.GetAiUsageRequest{UserId: id, Days: aiDays})
		}},
	)
}

func (s *Service) Tokens(ctx context.Context, adminID, userID uuid.UUID) (Result, error) {
	id := userID.String()
	s.journal.View(ctx, adminID, userID, "tokens")

	return s.gather(ctx, adminID,
		fetch{name: "sessions", service: ServiceUsers, call: func(ctx context.Context) (proto.Message, error) {
			return s.clients.Users.ListSessions(ctx, &usersv1.ListSessionsRequest{UserId: id})
		}},
		fetch{name: "agentTokens", service: ServiceUsers, call: func(ctx context.Context) (proto.Message, error) {
			return s.clients.Users.ListAgentTokens(ctx, &usersv1.ListAgentTokensRequest{UserId: id})
		}},
	)
}

type Cursor struct {
	Before time.Time
	Limit  int
}

func optionalTimestamp(t time.Time) *timestamppb.Timestamp {
	if t.IsZero() {
		return nil
	}

	return timestamppb.New(t)
}

func (s *Service) AI(ctx context.Context, adminID, userID uuid.UUID, days int, cursor Cursor) (Result, error) {
	id := userID.String()
	s.journal.View(ctx, adminID, userID, "ai")

	return s.gather(ctx, adminID,
		fetch{name: "usage", service: ServiceAssistant, call: func(ctx context.Context) (proto.Message, error) {
			return s.clients.Assistant.GetAiUsage(ctx, &assistantv1.GetAiUsageRequest{UserId: id, Days: int32(days)})
		}},
		fetch{name: "calls", service: ServiceAssistant, call: func(ctx context.Context) (proto.Message, error) {
			return s.clients.Assistant.ListAiCalls(ctx, &assistantv1.ListAiCallsRequest{
				UserId: id, Before: optionalTimestamp(cursor.Before), Limit: int32(pageLimit(cursor.Limit)),
			})
		}},
	)
}

func (s *Service) Library(ctx context.Context, adminID, userID uuid.UUID) (Result, error) {
	id := userID.String()
	s.journal.View(ctx, adminID, userID, "library")

	return s.gather(ctx, adminID,
		fetch{name: "summary", service: ServiceCards, call: func(ctx context.Context) (proto.Message, error) {
			return s.clients.Cards.GetLibrarySummary(ctx, &cardsv1.GetLibrarySummaryRequest{UserId: id})
		}},
		fetch{name: "folders", service: ServiceCards, call: func(ctx context.Context) (proto.Message, error) {
			return s.clients.Cards.ListFolders(ctx, &cardsv1.ListFoldersRequest{UserId: id})
		}},
		fetch{name: "decks", service: ServiceCards, call: func(ctx context.Context) (proto.Message, error) {
			return s.clients.Cards.ListUserDecks(ctx, &cardsv1.ListUserDecksRequest{UserId: id})
		}},
	)
}

func (s *Service) Deck(ctx context.Context, adminID, userID, deckID uuid.UUID) (Result, error) {
	s.journal.View(ctx, adminID, userID, "deck:"+deckID.String())

	return s.gather(ctx, adminID,
		fetch{name: "deck", service: ServiceCards, call: func(ctx context.Context) (proto.Message, error) {
			return s.clients.Cards.GetDeckCards(ctx, &cardsv1.GetDeckCardsRequest{
				UserId: userID.String(), DeckId: deckID.String(),
			})
		}},
	)
}

func (s *Service) Reviews(ctx context.Context, adminID, userID uuid.UUID, cursor Cursor) (Result, error) {
	s.journal.View(ctx, adminID, userID, "reviews")

	return s.gather(ctx, adminID,
		fetch{name: "reviews", service: ServiceCards, call: func(ctx context.Context) (proto.Message, error) {
			return s.clients.Cards.ListReviewLog(ctx, &cardsv1.ListReviewLogRequest{
				UserId: userID.String(), Before: optionalTimestamp(cursor.Before),
				Limit: int32(pageLimit(cursor.Limit)),
			})
		}},
	)
}

func (s *Service) Files(ctx context.Context, adminID, userID uuid.UUID, page Page) (Result, error) {
	id := userID.String()
	s.journal.View(ctx, adminID, userID, "files")

	return s.gather(ctx, adminID,
		fetch{name: "storage", service: ServiceDrive, call: func(ctx context.Context) (proto.Message, error) {
			return s.clients.Drive.GetStorage(ctx, &drivev1.GetStorageRequest{UserId: id})
		}},
		fetch{name: "files", service: ServiceDrive, call: func(ctx context.Context) (proto.Message, error) {
			return s.clients.Drive.ListStoredFiles(ctx, &drivev1.ListStoredFilesRequest{
				UserId: id, Limit: int32(pageLimit(page.Limit)), Offset: int32(max(page.Offset, 0)),
			})
		}},
	)
}

func (s *Service) Billing(ctx context.Context, adminID, userID uuid.UUID) (Result, error) {
	s.journal.View(ctx, adminID, userID, "billing")

	return s.gather(ctx, adminID,
		fetch{name: "billing", service: ServiceBilling, call: func(ctx context.Context) (proto.Message, error) {
			return s.clients.Billing.GetBillingAccount(ctx, &billingv1.GetBillingAccountRequest{
				UserId: userID.String(),
			})
		}},
	)
}

func (s *Service) Chat(
	ctx context.Context, adminID, userID uuid.UUID, conversation *uuid.UUID, cursor Cursor,
) (Result, error) {
	id := userID.String()
	s.journal.View(ctx, adminID, userID, "chat")

	conversationID := ""
	if conversation != nil {
		conversationID = conversation.String()
	}

	return s.gather(ctx, adminID,
		fetch{name: "conversations", service: ServiceAssistant, call: func(ctx context.Context) (proto.Message, error) {
			return s.clients.Assistant.ListConversations(ctx, &assistantv1.ListConversationsRequest{UserId: id})
		}},
		fetch{name: "messages", service: ServiceAssistant, call: func(ctx context.Context) (proto.Message, error) {
			return s.clients.Assistant.ListChatMessages(ctx, &assistantv1.ListChatMessagesRequest{
				UserId: id, ConversationId: conversationID, Before: optionalTimestamp(cursor.Before),
				Limit: int32(pageLimit(cursor.Limit)),
			})
		}},
		fetch{name: "reports", service: ServiceAssistant, call: func(ctx context.Context) (proto.Message, error) {
			return s.clients.Assistant.ListReports(ctx, &assistantv1.ListReportsRequest{UserId: id})
		}},
	)
}

type Log struct {
	Actions []JournalEntry
	Views   []JournalView
}

func (s *Service) Log(ctx context.Context, userID uuid.UUID) (Log, error) {
	actions, err := s.journal.Actions(ctx, userID)
	if err != nil {
		return Log{}, err
	}

	views, err := s.journal.Views(ctx, userID)
	if err != nil {
		return Log{}, err
	}

	return Log{Actions: actions, Views: views}, nil
}
