package app

import (
	"context"
	"errors"
	"time"
	"uuid"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	usersv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/users/v1"
	accountsdomain "github.com/aretedu/mneme-users/internal/accounts/domain"
	accountsusecase "github.com/aretedu/mneme-users/internal/accounts/usecase"
	agentsdomain "github.com/aretedu/mneme-users/internal/agents/domain"
	agentsusecase "github.com/aretedu/mneme-users/internal/agents/usecase"
	identitydomain "github.com/aretedu/mneme-users/internal/identity/domain"
	identityusecase "github.com/aretedu/mneme-users/internal/identity/usecase"
)

type adminServer struct {
	usersv1.UnimplementedAdminServiceServer

	accounts *accountsusecase.Service
	sessions *identityusecase.Service
	agents   *agentsusecase.Service
}

func (s adminServer) ListAccounts(
	ctx context.Context, req *usersv1.ListAccountsRequest,
) (*usersv1.ListAccountsResponse, error) {
	page, err := s.accounts.Search(ctx, req.GetQuery(), int(req.GetLimit()), int(req.GetOffset()))
	if err != nil {
		return nil, adminError(err)
	}

	out := make([]*usersv1.Account, 0, len(page.Users))

	for _, user := range page.Users {
		account, err := s.account(ctx, user, page.Identities[user.ID])
		if err != nil {
			return nil, adminError(err)
		}

		out = append(out, account)
	}

	return &usersv1.ListAccountsResponse{Accounts: out, Total: page.Total}, nil
}

func (s adminServer) GetAccount(
	ctx context.Context, req *usersv1.GetAccountRequest,
) (*usersv1.GetAccountResponse, error) {
	userID, err := parseUserID(req.GetUserId())
	if err != nil {
		return nil, err
	}

	user, identities, err := s.accounts.Profile(ctx, userID)
	if err != nil {
		return nil, adminError(err)
	}

	account, err := s.account(ctx, user, identities)
	if err != nil {
		return nil, adminError(err)
	}

	return &usersv1.GetAccountResponse{Account: account}, nil
}

func (s adminServer) account(
	ctx context.Context, user accountsdomain.User, identities []accountsdomain.Identity,
) (*usersv1.Account, error) {
	sessions, err := s.sessions.Sessions(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	tokens, err := s.agents.List(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	account := &usersv1.Account{
		Id:             user.ID.String(),
		DisplayName:    user.DisplayName,
		AvatarUrl:      user.AvatarURL,
		Role:           string(user.Role),
		CreatedAt:      timestamppb.New(user.CreatedAt),
		UpdatedAt:      timestamppb.New(user.UpdatedAt),
		BlockedAt:      optionalTime(user.BlockedAt),
		BlockedReason:  user.BlockedReason,
		ActiveSessions: int32(len(sessions)),
		AgentTokens:    int32(len(tokens)),
		LastSeenAt:     lastSeen(sessions, tokens),
		Identities:     make([]*usersv1.Identity, 0, len(identities)),
	}

	for _, identity := range identities {
		account.Identities = append(account.Identities, &usersv1.Identity{
			Provider:     identity.Provider,
			Subject:      identity.Subject,
			Email:        identity.Email,
			CreatedAt:    timestamppb.New(identity.CreatedAt),
			LastSignInAt: timestamppb.New(identity.LastSignInAt),
		})
	}

	return account, nil
}

func (s adminServer) ListSessions(
	ctx context.Context, req *usersv1.ListSessionsRequest,
) (*usersv1.ListSessionsResponse, error) {
	userID, err := parseUserID(req.GetUserId())
	if err != nil {
		return nil, err
	}

	sessions, err := s.sessions.Sessions(ctx, userID)
	if err != nil {
		return nil, adminError(err)
	}

	out := make([]*usersv1.Session, 0, len(sessions))
	for _, session := range sessions {
		out = append(out, &usersv1.Session{
			Id:         session.ID,
			CreatedAt:  timestamppb.New(session.CreatedAt),
			LastSeenAt: timestamppb.New(session.LastSeenAt),
			ExpiresAt:  timestamppb.New(session.ExpiresAt),
		})
	}

	return &usersv1.ListSessionsResponse{Sessions: out}, nil
}

func (s adminServer) ListAgentTokens(
	ctx context.Context, req *usersv1.ListAgentTokensRequest,
) (*usersv1.ListAgentTokensResponse, error) {
	userID, err := parseUserID(req.GetUserId())
	if err != nil {
		return nil, err
	}

	tokens, err := s.agents.List(ctx, userID)
	if err != nil {
		return nil, adminError(err)
	}

	names := map[string]string{}
	out := make([]*usersv1.AgentToken, 0, len(tokens))

	for _, token := range tokens {
		clientName := ""

		if token.ClientID != "" {
			name, seen := names[token.ClientID]
			if !seen {
				name, _ = s.agents.ClientName(ctx, token.ClientID)
				names[token.ClientID] = name
			}

			clientName = name
		}

		out = append(out, &usersv1.AgentToken{
			Id:               token.ID.String(),
			Kind:             string(token.Kind),
			Name:             token.Name,
			ClientId:         token.ClientID,
			ClientName:       clientName,
			Scope:            string(token.Scope),
			Prefix:           token.Prefix,
			AccessExpiresAt:  optionalTime(token.AccessExpiresAt),
			RefreshExpiresAt: optionalTime(token.RefreshExpiresAt),
			CreatedAt:        timestamppb.New(token.CreatedAt),
			LastUsedAt:       optionalTime(token.LastUsedAt),
		})
	}

	return &usersv1.ListAgentTokensResponse{Tokens: out}, nil
}

func (s adminServer) BlockAccount(
	ctx context.Context, req *usersv1.BlockAccountRequest,
) (*usersv1.BlockAccountResponse, error) {
	userID, err := parseUserID(req.GetUserId())
	if err != nil {
		return nil, err
	}

	if err := s.accounts.Block(ctx, userID, req.GetReason()); err != nil {
		return nil, adminError(err)
	}

	sessions, err := s.sessions.RevokeAll(ctx, userID)
	if err != nil {
		return nil, adminError(err)
	}

	tokens, err := s.agents.List(ctx, userID)
	if err != nil {
		return nil, adminError(err)
	}

	if err := s.agents.Forget(ctx, userID); err != nil {
		return nil, adminError(err)
	}

	return &usersv1.BlockAccountResponse{SessionsRevoked: sessions, TokensRevoked: int64(len(tokens))}, nil
}

func (s adminServer) UnblockAccount(
	ctx context.Context, req *usersv1.UnblockAccountRequest,
) (*usersv1.UnblockAccountResponse, error) {
	userID, err := parseUserID(req.GetUserId())
	if err != nil {
		return nil, err
	}

	if err := s.accounts.Unblock(ctx, userID); err != nil {
		return nil, adminError(err)
	}

	return &usersv1.UnblockAccountResponse{}, nil
}

func (s adminServer) RevokeSession(
	ctx context.Context, req *usersv1.RevokeSessionRequest,
) (*usersv1.RevokeSessionResponse, error) {
	userID, err := parseUserID(req.GetUserId())
	if err != nil {
		return nil, err
	}

	if err := s.sessions.RevokeSession(ctx, userID, req.GetSessionId()); err != nil {
		return nil, adminError(err)
	}

	return &usersv1.RevokeSessionResponse{}, nil
}

func (s adminServer) RevokeAllSessions(
	ctx context.Context, req *usersv1.RevokeAllSessionsRequest,
) (*usersv1.RevokeAllSessionsResponse, error) {
	userID, err := parseUserID(req.GetUserId())
	if err != nil {
		return nil, err
	}

	n, err := s.sessions.RevokeAll(ctx, userID)
	if err != nil {
		return nil, adminError(err)
	}

	return &usersv1.RevokeAllSessionsResponse{Revoked: n}, nil
}

func (s adminServer) RevokeAgentToken(
	ctx context.Context, req *usersv1.RevokeAgentTokenRequest,
) (*usersv1.RevokeAgentTokenResponse, error) {
	userID, err := parseUserID(req.GetUserId())
	if err != nil {
		return nil, err
	}

	tokenID, err := uuid.Parse(req.GetTokenId())
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid token id %q", req.GetTokenId())
	}

	if err := s.agents.Delete(ctx, userID, tokenID); err != nil {
		return nil, adminError(err)
	}

	return &usersv1.RevokeAgentTokenResponse{}, nil
}

func (s adminServer) DeleteAccount(
	ctx context.Context, req *usersv1.DeleteAccountRequest,
) (*usersv1.DeleteAccountResponse, error) {
	userID, err := parseUserID(req.GetUserId())
	if err != nil {
		return nil, err
	}

	if err := s.accounts.Delete(ctx, userID); err != nil {
		return nil, adminError(err)
	}

	return &usersv1.DeleteAccountResponse{}, nil
}

func parseUserID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil() {
		return uuid.UUID{}, status.Errorf(codes.InvalidArgument, "invalid user id %q", raw)
	}

	return id, nil
}

func adminError(err error) error {
	switch {
	case errors.Is(err, accountsdomain.ErrNotFound), errors.Is(err, identitydomain.ErrNotFound),
		errors.Is(err, agentsdomain.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, accountsdomain.ErrInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	}

	return err
}

func optionalTime(t *time.Time) *timestamppb.Timestamp {
	if t == nil {
		return nil
	}

	return timestamppb.New(*t)
}

func lastSeen(sessions []identityusecase.SessionInfo, tokens []agentsdomain.Token) *timestamppb.Timestamp {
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

	if latest.IsZero() {
		return nil
	}

	return timestamppb.New(latest)
}
