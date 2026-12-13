package usecase

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"sync"
	"time"
	"uuid"

	auditv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/audit/v1"
)

type EventQuery struct {
	Before   time.Time
	BeforeID string
	Services []string
	Kinds    []string
	Limit    int
}

type EventPage struct {
	Events      []*auditv1.Event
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
		if _, ok := s.clients.Audit[name]; !ok {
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
	req := &auditv1.ListEventsRequest{
		UserId: userID.String(), Before: optionalTimestamp(q.Before), BeforeId: q.BeforeID, Kinds: q.Kinds,
		Limit: int32(limit),
	}

	ctx = s.outgoing(ctx, adminID)
	lists := make([][]*auditv1.Event, len(services))
	errs := make([]error, len(services))

	var wg sync.WaitGroup

	for i, name := range services {
		wg.Go(func() {
			callCtx, cancel := context.WithTimeout(ctx, s.timeout(name))
			defer cancel()

			resp, err := s.clients.Audit[name].ListEvents(callCtx, req)
			lists[i], errs[i] = resp.GetEvents(), err
		})
	}

	wg.Wait()

	page := EventPage{}

	for i, err := range errs {
		switch {
		case err == nil:
			page.Events = append(page.Events, lists[i]...)
		case unavailable(err):
			page.Unavailable = append(page.Unavailable, services[i])
		default:
			return EventPage{}, translate(err)
		}
	}

	slices.SortFunc(page.Events, func(a, b *auditv1.Event) int {
		if c := b.GetAt().AsTime().Compare(a.GetAt().AsTime()); c != 0 {
			return c
		}

		return cmp.Compare(b.GetId(), a.GetId())
	})

	if len(page.Events) > limit {
		page.Events = page.Events[:limit]
	}

	if len(page.Events) == limit {
		last := page.Events[limit-1]
		page.Next = &EventCursor{Before: last.GetAt().AsTime(), BeforeID: last.GetId()}
	}

	return page, nil
}
