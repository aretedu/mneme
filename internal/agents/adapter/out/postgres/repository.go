package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	dbgen "github.com/aretedu/mneme-users/internal/agents/adapter/out/postgres/sqlc"
	"github.com/aretedu/mneme-users/internal/agents/domain"
	"github.com/aretedu/mneme-users/internal/agents/usecase"
)

type Querier = dbgen.DBTX

type Repository struct {
	queries *dbgen.Queries
}

var _ usecase.Repository = (*Repository)(nil)

func NewRepository(db Querier) *Repository {
	return &Repository{queries: dbgen.New(db)}
}

func notFound(err error, what string) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}

	return fmt.Errorf("%s: %w", what, err)
}

func (r *Repository) InsertClient(ctx context.Context, c domain.Client) error {
	err := r.queries.InsertClient(ctx, dbgen.InsertClientParams{
		ID: c.ID, Name: c.Name, RedirectUris: c.RedirectURIs, CreatedAt: c.CreatedAt,
	})
	if err != nil {
		return fmt.Errorf("insert client: %w", err)
	}

	return nil
}

func (r *Repository) GetClient(ctx context.Context, id string) (domain.Client, error) {
	row, err := r.queries.GetClient(ctx, id)
	if err != nil {
		return domain.Client{}, notFound(err, "get client")
	}

	return domain.Client{
		ID: row.ID, Name: row.Name, RedirectURIs: row.RedirectUris, CreatedAt: row.CreatedAt.UTC(),
	}, nil
}

func (r *Repository) DeleteStaleClients(ctx context.Context, before time.Time) error {
	if err := r.queries.DeleteStaleClients(ctx, before); err != nil {
		return fmt.Errorf("delete stale clients: %w", err)
	}

	return nil
}

func (r *Repository) InsertRequest(ctx context.Context, req domain.Request) error {
	err := r.queries.InsertRequest(ctx, dbgen.InsertRequestParams{
		ID:            req.ID,
		ClientID:      req.ClientID,
		RedirectUri:   req.RedirectURI,
		State:         req.State,
		CodeChallenge: req.Challenge,
		Scope:         string(req.Scope),
		CreatedAt:     req.CreatedAt,
		ExpiresAt:     req.ExpiresAt,
	})
	if err != nil {
		return fmt.Errorf("insert request: %w", err)
	}

	return nil
}

func requestFromRow(row dbgen.OauthRequest) domain.Request {
	return domain.Request{
		ID:          row.ID,
		ClientID:    row.ClientID,
		RedirectURI: row.RedirectUri,
		State:       row.State,
		Challenge:   row.CodeChallenge,
		Scope:       domain.Scope(row.Scope),
		CreatedAt:   row.CreatedAt.UTC(),
		ExpiresAt:   row.ExpiresAt.UTC(),
	}
}

func (r *Repository) GetRequest(ctx context.Context, id string, now time.Time) (domain.Request, error) {
	row, err := r.queries.GetRequest(ctx, dbgen.GetRequestParams{ID: id, ExpiresAt: now})
	if err != nil {
		return domain.Request{}, notFound(err, "get request")
	}

	return requestFromRow(row), nil
}

func (r *Repository) TakeRequest(ctx context.Context, id string, now time.Time) (domain.Request, error) {
	row, err := r.queries.TakeRequest(ctx, dbgen.TakeRequestParams{ID: id, ExpiresAt: now})
	if err != nil {
		return domain.Request{}, notFound(err, "take request")
	}

	return requestFromRow(row), nil
}

func (r *Repository) InsertCode(ctx context.Context, c domain.Code) error {
	err := r.queries.InsertCode(ctx, dbgen.InsertCodeParams{
		CodeHash:      c.Hash,
		ClientID:      c.ClientID,
		UserID:        c.UserID,
		RedirectUri:   c.RedirectURI,
		CodeChallenge: c.Challenge,
		Scope:         string(c.Scope),
		ExpiresAt:     c.ExpiresAt,
	})
	if err != nil {
		return fmt.Errorf("insert code: %w", err)
	}

	return nil
}

func (r *Repository) TakeCode(ctx context.Context, hash []byte) (domain.Code, error) {
	row, err := r.queries.TakeCode(ctx, hash)
	if err != nil {
		return domain.Code{}, notFound(err, "take code")
	}

	return domain.Code{
		Hash:        row.CodeHash,
		ClientID:    row.ClientID,
		UserID:      row.UserID,
		RedirectURI: row.RedirectUri,
		Challenge:   row.CodeChallenge,
		Scope:       domain.Scope(row.Scope),
		ExpiresAt:   row.ExpiresAt.UTC(),
	}, nil
}

func optional(s string) *string {
	if s == "" {
		return nil
	}

	return &s
}

func utc(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}

	v := t.UTC()

	return &v
}

func tokenFromRow(row dbgen.AgentToken) domain.Token {
	token := domain.Token{
		ID:               row.ID,
		UserID:           row.UserID,
		Kind:             domain.Kind(row.Kind),
		Name:             row.Name,
		Scope:            domain.Scope(row.Scope),
		Prefix:           row.Prefix,
		AccessHash:       row.AccessHash,
		AccessExpiresAt:  utc(row.AccessExpiresAt),
		RefreshHash:      row.RefreshHash,
		RefreshExpiresAt: utc(row.RefreshExpiresAt),
		CreatedAt:        row.CreatedAt.UTC(),
		LastUsedAt:       utc(row.LastUsedAt),
	}
	if row.ClientID != nil {
		token.ClientID = *row.ClientID
	}

	return token
}

func (r *Repository) InsertToken(ctx context.Context, t domain.Token) error {
	err := r.queries.InsertToken(ctx, dbgen.InsertTokenParams{
		ID:               t.ID,
		UserID:           t.UserID,
		Kind:             string(t.Kind),
		Name:             t.Name,
		ClientID:         optional(t.ClientID),
		Scope:            string(t.Scope),
		Prefix:           t.Prefix,
		AccessHash:       t.AccessHash,
		AccessExpiresAt:  t.AccessExpiresAt,
		RefreshHash:      t.RefreshHash,
		RefreshExpiresAt: t.RefreshExpiresAt,
		CreatedAt:        t.CreatedAt,
		LastUsedAt:       t.LastUsedAt,
	})
	if err != nil {
		return fmt.Errorf("insert token: %w", err)
	}

	return nil
}

func (r *Repository) FindByAccess(ctx context.Context, hash []byte) (domain.Token, error) {
	row, err := r.queries.FindTokenByAccess(ctx, hash)
	if err != nil {
		return domain.Token{}, notFound(err, "find token")
	}

	return tokenFromRow(row), nil
}

func (r *Repository) FindByRefresh(ctx context.Context, hash []byte) (domain.Token, error) {
	row, err := r.queries.FindTokenByRefresh(ctx, hash)
	if err != nil {
		return domain.Token{}, notFound(err, "find token")
	}

	return tokenFromRow(row), nil
}

func (r *Repository) RotateToken(ctx context.Context, id uuid.UUID, oldRefresh []byte, t domain.Token) error {
	n, err := r.queries.RotateToken(ctx, dbgen.RotateTokenParams{
		ID:               id,
		OldRefresh:       oldRefresh,
		Prefix:           t.Prefix,
		AccessHash:       t.AccessHash,
		AccessExpiresAt:  t.AccessExpiresAt,
		RefreshHash:      t.RefreshHash,
		RefreshExpiresAt: t.RefreshExpiresAt,
	})
	if err != nil {
		return fmt.Errorf("rotate token: %w", err)
	}

	if n == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *Repository) TouchToken(ctx context.Context, id uuid.UUID, at time.Time) error {
	if err := r.queries.TouchToken(ctx, dbgen.TouchTokenParams{ID: id, LastUsedAt: &at}); err != nil {
		return fmt.Errorf("touch token: %w", err)
	}

	return nil
}

func (r *Repository) ListTokens(ctx context.Context, userID uuid.UUID) ([]domain.Token, error) {
	rows, err := r.queries.ListTokens(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list tokens: %w", err)
	}

	out := make([]domain.Token, 0, len(rows))
	for _, row := range rows {
		out = append(out, tokenFromRow(row))
	}

	return out, nil
}

func (r *Repository) CountPersonal(ctx context.Context, userID uuid.UUID) (int, error) {
	n, err := r.queries.CountPersonalTokens(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("count tokens: %w", err)
	}

	return int(n), nil
}

func (r *Repository) DeleteToken(ctx context.Context, userID, id uuid.UUID) error {
	n, err := r.queries.DeleteToken(ctx, dbgen.DeleteTokenParams{ID: id, UserID: userID})
	if err != nil {
		return fmt.Errorf("delete token: %w", err)
	}

	if n == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *Repository) RevokeByHash(ctx context.Context, hash []byte) error {
	if err := r.queries.RevokeToken(ctx, hash); err != nil {
		return fmt.Errorf("revoke token: %w", err)
	}

	return nil
}

func (r *Repository) DeleteExpired(ctx context.Context, now time.Time) error {
	if err := r.queries.DeleteExpiredRequests(ctx, now); err != nil {
		return fmt.Errorf("delete expired requests: %w", err)
	}

	if err := r.queries.DeleteExpiredCodes(ctx, now); err != nil {
		return fmt.Errorf("delete expired codes: %w", err)
	}

	if err := r.queries.DeleteExpiredTokens(ctx, &now); err != nil {
		return fmt.Errorf("delete expired tokens: %w", err)
	}

	return nil
}

func (r *Repository) DeleteUserData(ctx context.Context, userID uuid.UUID) error {
	if err := r.queries.DeleteUserCodes(ctx, userID); err != nil {
		return fmt.Errorf("delete user codes: %w", err)
	}

	if err := r.queries.DeleteUserTokens(ctx, userID); err != nil {
		return fmt.Errorf("delete user tokens: %w", err)
	}

	return nil
}
