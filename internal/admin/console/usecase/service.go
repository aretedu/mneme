package usecase

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"sync"
	"time"
	"uuid"

	"github.com/aretedu/mneme/kit/audit"
)

const (
	callTimeout = 10 * time.Second
	defaultPage = 50
	maxPage     = 200
	aiDays      = 30
)

var (
	ErrNotFound    = errors.New("not found")
	ErrInvalid     = errors.New("invalid request")
	ErrUnavailable = errors.New("service unavailable")
)

type StatusError struct {
	Message string
}

func (e *StatusError) Error() string {
	return e.Message
}

type Service struct {
	sources Sources
	journal Journal
}

func NewService(sources Sources, journal Journal) *Service {
	return &Service{sources: sources, journal: journal}
}

type Part struct {
	Name  string
	Value any
}

type Result struct {
	Parts       []Part
	Unavailable []string
}

func (r Result) Get(name string) any {
	for _, p := range r.Parts {
		if p.Name == name {
			return p.Value
		}
	}

	return nil
}

type fetch struct {
	name    string
	service string
	call    func(ctx context.Context) (any, error)
}

func part[T any](name, service string, call func(ctx context.Context) (T, error)) fetch {
	return fetch{name: name, service: service, call: func(ctx context.Context) (any, error) {
		return call(ctx)
	}}
}

func (s *Service) gather(ctx context.Context, adminID uuid.UUID, fetches ...fetch) (Result, error) {
	ctx = audit.AsAdmin(ctx, adminID)
	parts := make([]Part, len(fetches))
	errs := make([]error, len(fetches))

	var wg sync.WaitGroup

	for i, f := range fetches {
		wg.Go(func() {
			callCtx, cancel := context.WithTimeout(ctx, callTimeout)
			defer cancel()

			value, err := f.call(callCtx)
			parts[i], errs[i] = Part{Name: f.name, Value: value}, err
		})
	}

	wg.Wait()

	out := Result{Parts: make([]Part, 0, len(fetches))}

	for i, err := range errs {
		switch {
		case err == nil:
			out.Parts = append(out.Parts, parts[i])
		case known(err):
			return Result{}, err
		default:
			slog.WarnContext(ctx, "admin part unavailable", "part", fetches[i].name, "err", err)

			if !slices.Contains(out.Unavailable, fetches[i].service) {
				out.Unavailable = append(out.Unavailable, fetches[i].service)
			}
		}
	}

	return out, nil
}

func known(err error) bool {
	_, conflict := errors.AsType[*StatusError](err)

	return conflict || errors.Is(err, ErrNotFound) || errors.Is(err, ErrInvalid)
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
	search := func(ctx context.Context) (AccountList, error) {
		return s.sources.Users.ListAccounts(ctx, page.Query, pageLimit(page.Limit), max(page.Offset, 0))
	}

	accounts, err := s.gather(ctx, adminID, part("accounts", ServiceUsers, search))
	if err != nil {
		return Result{}, err
	}

	list, ok := accounts.Get("accounts").(AccountList)
	if !ok {
		return accounts, nil
	}

	ids := make([]uuid.UUID, 0, len(list.Accounts))

	for _, account := range list.Accounts {
		if id, err := uuid.Parse(account.ID); err == nil {
			ids = append(ids, id)
		}
	}

	if len(ids) == 0 {
		return accounts, nil
	}

	plans, err := s.gather(ctx, adminID, part("plans", ServiceBilling, func(ctx context.Context) (Plans, error) {
		return s.sources.Billing.Plans(ctx, ids)
	}))
	if err != nil {
		return Result{}, err
	}

	accounts.Parts = append(accounts.Parts, plans.Parts...)
	accounts.Unavailable = append(accounts.Unavailable, plans.Unavailable...)

	return accounts, nil
}

func (s *Service) Overview(ctx context.Context, adminID, userID uuid.UUID) (Result, error) {
	s.journal.View(ctx, adminID, userID, "overview")

	return s.gather(ctx, adminID,
		part("account", ServiceUsers, func(ctx context.Context) (Account, error) {
			return s.sources.Users.GetAccount(ctx, userID)
		}),
		part("library", ServiceCards, func(ctx context.Context) (LibrarySummary, error) {
			return s.sources.Cards.LibrarySummary(ctx, userID)
		}),
		part("storage", ServiceDrive, func(ctx context.Context) (Storage, error) {
			return s.sources.Drive.Storage(ctx, userID)
		}),
		part("billing", ServiceBilling, func(ctx context.Context) (BillingAccount, error) {
			return s.sources.Billing.Account(ctx, userID)
		}),
		part("ai", ServiceAssistant, func(ctx context.Context) (AIUsage, error) {
			return s.sources.Assistant.AIUsage(ctx, userID, aiDays)
		}),
	)
}

func (s *Service) Tokens(ctx context.Context, adminID, userID uuid.UUID) (Result, error) {
	s.journal.View(ctx, adminID, userID, "tokens")

	return s.gather(ctx, adminID,
		part("sessions", ServiceUsers, func(ctx context.Context) (Sessions, error) {
			return s.sources.Users.ListSessions(ctx, userID)
		}),
		part("agentTokens", ServiceUsers, func(ctx context.Context) (AgentTokens, error) {
			return s.sources.Users.ListAgentTokens(ctx, userID)
		}),
	)
}

type Cursor struct {
	Before time.Time
	Limit  int
}

func (s *Service) AI(ctx context.Context, adminID, userID uuid.UUID, days int, cursor Cursor) (Result, error) {
	s.journal.View(ctx, adminID, userID, "ai")

	return s.gather(ctx, adminID,
		part("usage", ServiceAssistant, func(ctx context.Context) (AIUsage, error) {
			return s.sources.Assistant.AIUsage(ctx, userID, days)
		}),
		part("calls", ServiceAssistant, func(ctx context.Context) (AICalls, error) {
			return s.sources.Assistant.AICalls(ctx, userID, cursor.Before, pageLimit(cursor.Limit))
		}),
	)
}

func (s *Service) Library(ctx context.Context, adminID, userID uuid.UUID) (Result, error) {
	s.journal.View(ctx, adminID, userID, "library")

	return s.gather(ctx, adminID,
		part("summary", ServiceCards, func(ctx context.Context) (LibrarySummary, error) {
			return s.sources.Cards.LibrarySummary(ctx, userID)
		}),
		part("folders", ServiceCards, func(ctx context.Context) (Folders, error) {
			return s.sources.Cards.Folders(ctx, userID)
		}),
		part("decks", ServiceCards, func(ctx context.Context) (Decks, error) {
			return s.sources.Cards.Decks(ctx, userID)
		}),
	)
}

func (s *Service) Deck(ctx context.Context, adminID, userID, deckID uuid.UUID) (Result, error) {
	s.journal.View(ctx, adminID, userID, "deck:"+deckID.String())

	return s.gather(ctx, adminID, part("deck", ServiceCards, func(ctx context.Context) (DeckCards, error) {
		return s.sources.Cards.DeckCards(ctx, userID, deckID)
	}))
}

func (s *Service) Reviews(ctx context.Context, adminID, userID uuid.UUID, cursor Cursor) (Result, error) {
	s.journal.View(ctx, adminID, userID, "reviews")

	return s.gather(ctx, adminID, part("reviews", ServiceCards, func(ctx context.Context) (ReviewLog, error) {
		return s.sources.Cards.ReviewLog(ctx, userID, cursor.Before, pageLimit(cursor.Limit))
	}))
}

func (s *Service) Files(ctx context.Context, adminID, userID uuid.UUID, page Page) (Result, error) {
	s.journal.View(ctx, adminID, userID, "files")

	return s.gather(ctx, adminID,
		part("storage", ServiceDrive, func(ctx context.Context) (Storage, error) {
			return s.sources.Drive.Storage(ctx, userID)
		}),
		part("files", ServiceDrive, func(ctx context.Context) (StoredFiles, error) {
			return s.sources.Drive.Files(ctx, userID, pageLimit(page.Limit), max(page.Offset, 0))
		}),
	)
}

func (s *Service) Billing(ctx context.Context, adminID, userID uuid.UUID) (Result, error) {
	s.journal.View(ctx, adminID, userID, "billing")

	return s.gather(ctx, adminID, part("billing", ServiceBilling, func(ctx context.Context) (BillingAccount, error) {
		return s.sources.Billing.Account(ctx, userID)
	}))
}

func (s *Service) Chat(
	ctx context.Context, adminID, userID uuid.UUID, conversation *uuid.UUID, cursor Cursor,
) (Result, error) {
	s.journal.View(ctx, adminID, userID, "chat")

	return s.gather(ctx, adminID,
		part("conversations", ServiceAssistant, func(ctx context.Context) (Conversations, error) {
			return s.sources.Assistant.Conversations(ctx, userID)
		}),
		part("messages", ServiceAssistant, func(ctx context.Context) (ChatMessages, error) {
			return s.sources.Assistant.ChatMessages(ctx, userID, conversation, cursor.Before, pageLimit(cursor.Limit))
		}),
		part("reports", ServiceAssistant, func(ctx context.Context) (Reports, error) {
			return s.sources.Assistant.Reports(ctx, userID)
		}),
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
