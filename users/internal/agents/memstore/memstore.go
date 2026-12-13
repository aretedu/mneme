package memstore

import (
	"bytes"
	"context"
	"slices"
	"sync"
	"time"
	"uuid"

	"github.com/aretedu/mneme-users/internal/agents/domain"
	"github.com/aretedu/mneme-users/internal/agents/usecase"
)

type Store struct {
	mu       sync.Mutex
	clients  map[string]domain.Client
	requests map[string]domain.Request
	codes    map[string]domain.Code
	tokens   map[uuid.UUID]domain.Token
}

var _ usecase.Repository = (*Store)(nil)

func New() *Store {
	return &Store{
		clients:  map[string]domain.Client{},
		requests: map[string]domain.Request{},
		codes:    map[string]domain.Code{},
		tokens:   map[uuid.UUID]domain.Token{},
	}
}

func (m *Store) InsertClient(_ context.Context, c domain.Client) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.clients[c.ID] = c

	return nil
}

func (m *Store) GetClient(_ context.Context, id string) (domain.Client, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	c, ok := m.clients[id]
	if !ok {
		return domain.Client{}, domain.ErrNotFound
	}

	return c, nil
}

func (m *Store) DeleteStaleClients(context.Context, time.Time) error { return nil }

func (m *Store) InsertRequest(_ context.Context, r domain.Request) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.requests[r.ID] = r

	return nil
}

func (m *Store) GetRequest(_ context.Context, id string, now time.Time) (domain.Request, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	r, ok := m.requests[id]
	if !ok || !now.Before(r.ExpiresAt) {
		return domain.Request{}, domain.ErrNotFound
	}

	return r, nil
}

func (m *Store) TakeRequest(ctx context.Context, id string, now time.Time) (domain.Request, error) {
	r, err := m.GetRequest(ctx, id, now)
	if err != nil {
		return r, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.requests, id)

	return r, nil
}

func (m *Store) InsertCode(_ context.Context, c domain.Code) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.codes[string(c.Hash)] = c

	return nil
}

func (m *Store) TakeCode(_ context.Context, hash []byte) (domain.Code, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	c, ok := m.codes[string(hash)]
	if !ok {
		return domain.Code{}, domain.ErrNotFound
	}

	delete(m.codes, string(hash))

	return c, nil
}

func (m *Store) InsertToken(_ context.Context, t domain.Token) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tokens[t.ID] = t

	return nil
}

func (m *Store) find(match func(domain.Token) bool) (domain.Token, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, t := range m.tokens {
		if match(t) {
			return t, nil
		}
	}

	return domain.Token{}, domain.ErrNotFound
}

func (m *Store) FindByAccess(_ context.Context, hash []byte) (domain.Token, error) {
	return m.find(func(t domain.Token) bool { return bytes.Equal(t.AccessHash, hash) })
}

func (m *Store) FindByRefresh(_ context.Context, hash []byte) (domain.Token, error) {
	return m.find(func(t domain.Token) bool { return t.RefreshHash != nil && bytes.Equal(t.RefreshHash, hash) })
}

func (m *Store) RotateToken(_ context.Context, id uuid.UUID, oldRefresh []byte, t domain.Token) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	current, ok := m.tokens[id]
	if !ok || !bytes.Equal(current.RefreshHash, oldRefresh) {
		return domain.ErrNotFound
	}

	m.tokens[id] = t

	return nil
}

func (m *Store) TouchToken(_ context.Context, id uuid.UUID, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	t := m.tokens[id]
	t.LastUsedAt = &at
	m.tokens[id] = t

	return nil
}

func (m *Store) ListTokens(_ context.Context, userID uuid.UUID) ([]domain.Token, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var out []domain.Token

	for _, t := range m.tokens {
		if t.UserID == userID {
			out = append(out, t)
		}
	}

	slices.SortFunc(out, func(a, b domain.Token) int { return b.CreatedAt.Compare(a.CreatedAt) })

	return out, nil
}

func (m *Store) CountPersonal(ctx context.Context, userID uuid.UUID) (int, error) {
	list, _ := m.ListTokens(ctx, userID)
	n := 0

	for _, t := range list {
		if t.Kind == domain.Personal {
			n++
		}
	}

	return n, nil
}

func (m *Store) DeleteToken(_ context.Context, userID, id uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	t, ok := m.tokens[id]
	if !ok || t.UserID != userID {
		return domain.ErrNotFound
	}

	delete(m.tokens, id)

	return nil
}

func (m *Store) RevokeByHash(_ context.Context, hash []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for id, t := range m.tokens {
		if bytes.Equal(t.AccessHash, hash) || (t.RefreshHash != nil && bytes.Equal(t.RefreshHash, hash)) {
			delete(m.tokens, id)
		}
	}

	return nil
}

func (m *Store) DeleteExpired(context.Context, time.Time) error { return nil }

func (m *Store) DeleteUserData(_ context.Context, userID uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for id, t := range m.tokens {
		if t.UserID == userID {
			delete(m.tokens, id)
		}
	}

	for key, c := range m.codes {
		if c.UserID == userID {
			delete(m.codes, key)
		}
	}

	return nil
}
