package usecase

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"sync"
	"time"
	"uuid"

	"github.com/aretedu/mneme/kit/audit"
)

type EventQuery struct {
	Before   time.Time
	BeforeID string
	Services []string
	Kinds    []string
	Limit    int
}

type EventPage struct {
	Events      []Event
	Unavailable []string
	Next        *EventCursor
}

type EventCursor struct {
	Before   time.Time
	BeforeID string
}

func (s *Service) Events(ctx context.Context, adminID, userID uuid.UUID, q EventQuery) (EventPage, error) {
	services := q.Services
	if len(services) == 0 {
		services = Services
	}

	for _, name := range services {
		if _, ok := s.sources.Events[name]; !ok {
			return EventPage{}, fmt.Errorf("%w: unknown service %q", ErrInvalid, name)
		}
	}

	if q.BeforeID != "" {
		if _, err := uuid.Parse(q.BeforeID); err != nil || q.Before.IsZero() {
			return EventPage{}, fmt.Errorf("%w: bad cursor", ErrInvalid)
		}
	}

	s.journal.View(ctx, adminID, userID, "events")

	limit := pageLimit(q.Limit)
	filter := EventFilter{Before: q.Before, BeforeID: q.BeforeID, Kinds: q.Kinds, Limit: limit}

	ctx = audit.AsAdmin(ctx, adminID)
	lists := make([][]Event, len(services))
	errs := make([]error, len(services))

	var wg sync.WaitGroup

	for i, name := range services {
		wg.Go(func() {
			callCtx, cancel := context.WithTimeout(ctx, callTimeout)
			defer cancel()

			lists[i], errs[i] = s.sources.Events[name].Events(callCtx, userID, filter)
		})
	}

	wg.Wait()

	page := EventPage{}

	for i, err := range errs {
		switch {
		case err == nil:
			page.Events = append(page.Events, lists[i]...)
		case known(err):
			return EventPage{}, err
		default:
			page.Unavailable = append(page.Unavailable, services[i])
		}
	}

	slices.SortFunc(page.Events, func(a, b Event) int {
		if c := b.At.Compare(a.At); c != 0 {
			return c
		}

		return cmp.Compare(b.ID, a.ID)
	})

	if len(page.Events) > limit {
		page.Events = page.Events[:limit]
	}

	if len(page.Events) == limit {
		last := page.Events[limit-1]
		page.Next = &EventCursor{Before: last.At, BeforeID: last.ID}
	}

	return page, nil
}
