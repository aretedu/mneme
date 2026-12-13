package mneme

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"uuid"

	console "github.com/aretedu/mneme/internal/admin/console/usecase"
	"github.com/aretedu/mneme/kit/audit"
)

type adminEvents struct {
	store *audit.Store
}

var _ console.Events = adminEvents{}

func (a adminEvents) Events(
	ctx context.Context, userID uuid.UUID, filter console.EventFilter,
) ([]console.Event, error) {
	q := audit.Query{UserID: userID, Kinds: filter.Kinds, Limit: filter.Limit, Before: filter.Before}

	if filter.BeforeID != "" {
		id, err := uuid.Parse(filter.BeforeID)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid before id %q", console.ErrInvalid, filter.BeforeID)
		}

		q.BeforeID = id
	}

	events, err := a.store.List(ctx, q)
	if errors.Is(err, audit.ErrInvalidQuery) {
		return nil, fmt.Errorf("%w: %w", console.ErrInvalid, err)
	}

	if err != nil {
		return nil, err
	}

	out := make([]console.Event, 0, len(events))
	for _, e := range events {
		out = append(out, toEvent(e))
	}

	return out, nil
}

func toEvent(e audit.Event) console.Event {
	data := []byte("{}")

	if len(e.Data) > 0 {
		if encoded, err := json.Marshal(e.Data); err == nil {
			data = encoded
		}
	}

	return console.Event{
		ID:          e.ID.String(),
		UserID:      e.UserID.String(),
		At:          e.At.UTC(),
		Service:     e.Service,
		Kind:        e.Kind,
		ActorType:   string(e.Actor.Type),
		ActorID:     e.Actor.ID,
		SubjectType: e.Subject.Type,
		SubjectID:   e.Subject.ID,
		DataJSON:    string(data),
	}
}
