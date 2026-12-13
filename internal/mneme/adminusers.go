package mneme

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	console "github.com/aretedu/mneme/internal/admin/console/usecase"
	"github.com/aretedu/mneme/internal/users"
	accountsdomain "github.com/aretedu/mneme/internal/users/accounts/domain"
	agentsdomain "github.com/aretedu/mneme/internal/users/agents/domain"
	identitydomain "github.com/aretedu/mneme/internal/users/identity/domain"
	identityusecase "github.com/aretedu/mneme/internal/users/identity/usecase"
)

type adminUsers struct {
	users *users.Group
}

var _ console.Users = adminUsers{}

func usersError(err error) error {
	switch {
	case errors.Is(err, accountsdomain.ErrNotFound), errors.Is(err, identitydomain.ErrNotFound),
		errors.Is(err, agentsdomain.ErrNotFound):
		return fmt.Errorf("%w: %w", console.ErrNotFound, err)
	case errors.Is(err, accountsdomain.ErrInvalid):
		return fmt.Errorf("%w: %w", console.ErrInvalid, err)
	}

	return err
}

func (a adminUsers) ListAccounts(ctx context.Context, query string, limit, offset int) (console.AccountList, error) {
	page, err := a.users.Accounts().Search(ctx, query, limit, offset)
	if err != nil {
		return console.AccountList{}, usersError(err)
	}

	out := make([]console.Account, 0, len(page.Users))

	for _, user := range page.Users {
		account, err := a.account(ctx, user, page.Identities[user.ID])
		if err != nil {
			return console.AccountList{}, usersError(err)
		}

		out = append(out, account)
	}

	return console.AccountList{Accounts: out, Total: page.Total}, nil
}

func (a adminUsers) GetAccount(ctx context.Context, userID uuid.UUID) (console.Account, error) {
	user, identities, err := a.users.Accounts().Profile(ctx, userID)
	if err != nil {
		return console.Account{}, usersError(err)
	}

	account, err := a.account(ctx, user, identities)
	if err != nil {
		return console.Account{}, usersError(err)
	}

	return account, nil
}

func (a adminUsers) account(
	ctx context.Context, user accountsdomain.User, identities []accountsdomain.Identity,
) (console.Account, error) {
	sessions, err := a.users.Sessions().Sessions(ctx, user.ID)
	if err != nil {
		return console.Account{}, err
	}

	tokens, err := a.users.Agents().List(ctx, user.ID)
	if err != nil {
		return console.Account{}, err
	}

	account := console.Account{
		ID:             user.ID.String(),
		DisplayName:    user.DisplayName,
		AvatarURL:      user.AvatarURL,
		Role:           string(user.Role),
		CreatedAt:      console.Time(user.CreatedAt),
		UpdatedAt:      console.Time(user.UpdatedAt),
		BlockedAt:      console.OptionalTime(user.BlockedAt),
		BlockedReason:  user.BlockedReason,
		ActiveSessions: len(sessions),
		AgentTokens:    len(tokens),
		LastSeenAt:     lastSeen(sessions, tokens),
		Identities:     make([]console.Identity, 0, len(identities)),
	}

	for _, identity := range identities {
		account.Identities = append(account.Identities, console.Identity{
			Provider:     identity.Provider,
			Subject:      identity.Subject,
			Email:        identity.Email,
			CreatedAt:    console.Time(identity.CreatedAt),
			LastSignInAt: console.Time(identity.LastSignInAt),
		})
	}

	return account, nil
}

func (a adminUsers) ListSessions(ctx context.Context, userID uuid.UUID) (console.Sessions, error) {
	sessions, err := a.users.Sessions().Sessions(ctx, userID)
	if err != nil {
		return console.Sessions{}, usersError(err)
	}

	out := make([]console.Session, 0, len(sessions))
	for _, session := range sessions {
		out = append(out, console.Session{
			ID:         session.ID,
			CreatedAt:  console.Time(session.CreatedAt),
			LastSeenAt: console.Time(session.LastSeenAt),
			ExpiresAt:  console.Time(session.ExpiresAt),
		})
	}

	return console.Sessions{Sessions: out}, nil
}

func (a adminUsers) ListAgentTokens(ctx context.Context, userID uuid.UUID) (console.AgentTokens, error) {
	tokens, err := a.users.Agents().List(ctx, userID)
	if err != nil {
		return console.AgentTokens{}, usersError(err)
	}

	names := map[string]string{}
	out := make([]console.AgentToken, 0, len(tokens))

	for _, token := range tokens {
		clientName := ""

		if token.ClientID != "" {
			name, seen := names[token.ClientID]
			if !seen {
				name, _ = a.users.Agents().ClientName(ctx, token.ClientID)
				names[token.ClientID] = name
			}

			clientName = name
		}

		out = append(out, console.AgentToken{
			ID:               token.ID.String(),
			Kind:             string(token.Kind),
			Name:             token.Name,
			ClientID:         token.ClientID,
			ClientName:       clientName,
			Scope:            string(token.Scope),
			Prefix:           token.Prefix,
			AccessExpiresAt:  console.OptionalTime(token.AccessExpiresAt),
			RefreshExpiresAt: console.OptionalTime(token.RefreshExpiresAt),
			CreatedAt:        console.Time(token.CreatedAt),
			LastUsedAt:       console.OptionalTime(token.LastUsedAt),
		})
	}

	return console.AgentTokens{Tokens: out}, nil
}

func (a adminUsers) BlockAccount(ctx context.Context, userID uuid.UUID, reason string) (console.Blocked, error) {
	if err := a.users.Accounts().Block(ctx, userID, reason); err != nil {
		return console.Blocked{}, usersError(err)
	}

	sessions, err := a.users.Sessions().RevokeAll(ctx, userID)
	if err != nil {
		return console.Blocked{}, usersError(err)
	}

	tokens, err := a.users.Agents().List(ctx, userID)
	if err != nil {
		return console.Blocked{}, usersError(err)
	}

	if err := a.users.Agents().Forget(ctx, userID); err != nil {
		return console.Blocked{}, usersError(err)
	}

	return console.Blocked{SessionsRevoked: sessions, TokensRevoked: int64(len(tokens))}, nil
}

func (a adminUsers) UnblockAccount(ctx context.Context, userID uuid.UUID) error {
	return usersError(a.users.Accounts().Unblock(ctx, userID))
}

func (a adminUsers) RevokeSession(ctx context.Context, userID uuid.UUID, sessionID string) error {
	return usersError(a.users.Sessions().RevokeSession(ctx, userID, sessionID))
}

func (a adminUsers) RevokeAllSessions(ctx context.Context, userID uuid.UUID) (console.Revoked, error) {
	n, err := a.users.Sessions().RevokeAll(ctx, userID)
	if err != nil {
		return console.Revoked{}, usersError(err)
	}

	return console.Revoked{Revoked: n}, nil
}

func (a adminUsers) RevokeAgentToken(ctx context.Context, userID, tokenID uuid.UUID) error {
	return usersError(a.users.Agents().Delete(ctx, userID, tokenID))
}

func (a adminUsers) DeleteAccount(ctx context.Context, userID uuid.UUID) error {
	return usersError(a.users.Accounts().Delete(ctx, userID))
}

func lastSeen(sessions []identityusecase.SessionInfo, tokens []agentsdomain.Token) *time.Time {
	var latest time.Time

	for _, session := range sessions {
		if session.LastSeenAt.After(latest) {
			latest = session.LastSeenAt
		}
	}

	for _, token := range tokens {
		if token.LastUsedAt != nil && token.LastUsedAt.After(latest) {
			latest = *token.LastUsedAt
		}
	}

	return console.Time(latest)
}
