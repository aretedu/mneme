package audit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aretedu/mneme-kit/auth"
)

type ActorType string

const (
	ActorUser   ActorType = "user"
	ActorAgent  ActorType = "agent"
	ActorAdmin  ActorType = "admin"
	ActorSystem ActorType = "system"
)

const (
	MaxDataBytes = 4096
	MaxLimit     = 200
	DefaultLimit = 50
)

var ErrInvalidQuery = errors.New("invalid audit query")

type Actor struct {
	Type ActorType
	ID   string
}

type Subject struct {
	Type string
	ID   string
}

type Event struct {
	ID      uuid.UUID
	UserID  uuid.UUID
	At      time.Time
	Service string
	Kind    string
	Actor   Actor
	Subject Subject
	Data    map[string]any
}

type Query struct {
	UserID   uuid.UUID
	Before   time.Time
	BeforeID uuid.UUID
	Kinds    []string
	Limit    int
}

type actorKey struct{}

func WithActor(ctx context.Context, actor Actor) context.Context {
	return context.WithValue(ctx, actorKey{}, actor)
}

func ActorFrom(ctx context.Context) Actor {
	if actor, ok := ctx.Value(actorKey{}).(Actor); ok && actor.Type != "" {
		return actor
	}

	if id, ok := auth.UserID(ctx); ok {
		return Actor{Type: ActorUser, ID: id.String()}
	}

	return Actor{Type: ActorSystem}
}

type Store struct {
	pool         *pgxpool.Pool
	service      string
	now          func() time.Time
	writeTimeout time.Duration
}

func NewStore(pool *pgxpool.Pool, service string) *Store {
	return &Store{pool: pool, service: service, now: time.Now, writeTimeout: 3 * time.Second}
}

func (s *Store) Service() string {
	return s.service
}

func (s *Store) Record(ctx context.Context, userID uuid.UUID, kind string, subject Subject, data map[string]any) {
	if s == nil || userID == uuid.Nil() || kind == "" {
		return
	}

	actor := ActorFrom(ctx)

	payload, err := encodeData(data)
	if err != nil {
		slog.WarnContext(ctx, "audit event data dropped", "kind", kind, "err", err)

		payload = []byte("{}")
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.writeTimeout)
	defer cancel()

	_, err = s.pool.Exec(ctx, `INSERT INTO audit_events
		(id, user_id, at, kind, actor_type, actor_id, subject_type, subject_id, data)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		uuid.NewV7(), userID, s.now().UTC(), kind, string(actor.Type), clip(actor.ID, 64),
		clip(subject.Type, 32), clip(subject.ID, 64), payload)
	if err != nil {
		slog.WarnContext(ctx, "audit event not recorded", "kind", kind, "user_id", userID.String(), "err", err)
	}
}

func (s *Store) List(ctx context.Context, q Query) ([]Event, error) {
	if q.UserID == uuid.Nil() {
		return nil, fmt.Errorf("%w: user id is required", ErrInvalidQuery)
	}

	limit := q.Limit
	if limit <= 0 {
		limit = DefaultLimit
	}

	limit = min(limit, MaxLimit)

	before := q.Before
	if before.IsZero() {
		before = time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC)
	}

	beforeID := q.BeforeID
	if q.Before.IsZero() || beforeID == uuid.Nil() {
		beforeID = uuid.Max()
	}

	kinds := q.Kinds
	if kinds == nil {
		kinds = []string{}
	}

	rows, err := s.pool.Query(ctx, `SELECT id, user_id, at, kind, actor_type, actor_id, subject_type, subject_id, data
		FROM audit_events
		WHERE user_id = $1 AND (at, id) < ($2, $3) AND (cardinality($4::text[]) = 0 OR kind = ANY($4))
		ORDER BY at DESC, id DESC
		LIMIT $5`, q.UserID, before, beforeID, kinds, limit)
	if err != nil {
		return nil, fmt.Errorf("list audit events: %w", err)
	}

	events, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Event, error) {
		var (
			e         Event
			actorType string
			data      []byte
		)

		if err := row.Scan(&e.ID, &e.UserID, &e.At, &e.Kind, &actorType, &e.Actor.ID,
			&e.Subject.Type, &e.Subject.ID, &data); err != nil {
			return Event{}, err
		}

		e.Service = s.service
		e.Actor.Type = ActorType(actorType)

		if err := json.Unmarshal(data, &e.Data); err != nil {
			return Event{}, err
		}

		return e, nil
	})
	if err != nil {
		return nil, fmt.Errorf("scan audit events: %w", err)
	}

	return events, nil
}

func (s *Store) DeleteUser(ctx context.Context, userID uuid.UUID) (int64, error) {
	tag, err := s.pool.Exec(ctx, `DELETE FROM audit_events WHERE user_id = $1`, userID)
	if err != nil {
		return 0, fmt.Errorf("delete audit events: %w", err)
	}

	return tag.RowsAffected(), nil
}

func (s *Store) Purge(ctx context.Context, before time.Time) (int64, error) {
	tag, err := s.pool.Exec(ctx, `DELETE FROM audit_events WHERE at < $1`, before)
	if err != nil {
		return 0, fmt.Errorf("purge audit events: %w", err)
	}

	return tag.RowsAffected(), nil
}

func (s *Store) Janitor(retention, every time.Duration) func(context.Context) error {
	return func(ctx context.Context) error {
		if retention <= 0 {
			<-ctx.Done()
			return nil
		}

		ticker := time.NewTicker(every)
		defer ticker.Stop()

		for {
			n, err := s.Purge(ctx, s.now().Add(-retention))
			if err != nil && ctx.Err() == nil {
				slog.WarnContext(ctx, "audit purge failed", "err", err)
			} else if n > 0 {
				slog.InfoContext(ctx, "audit events purged", "count", n)
			}

			select {
			case <-ctx.Done():
				return nil
			case <-ticker.C:
			}
		}
	}
}

func encodeData(data map[string]any) ([]byte, error) {
	if len(data) == 0 {
		return []byte("{}"), nil
	}

	payload, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("encode: %w", err)
	}

	if len(payload) > MaxDataBytes {
		return nil, fmt.Errorf("data is %d bytes, limit %d", len(payload), MaxDataBytes)
	}

	return payload, nil
}

func clip(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}

	return string(r[:n])
}

type Recorder interface {
	Record(ctx context.Context, userID uuid.UUID, kind string, subject Subject, data map[string]any)
}

type discard struct{}

func (discard) Record(context.Context, uuid.UUID, string, Subject, map[string]any) {}

var Discard Recorder = discard{}

var _ Recorder = (*Store)(nil)
