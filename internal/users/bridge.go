package users

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/aretedu/mneme/internal/users/accounts"
	accountsdomain "github.com/aretedu/mneme/internal/users/accounts/domain"
	identitydomain "github.com/aretedu/mneme/internal/users/identity/domain"
	identityusecase "github.com/aretedu/mneme/internal/users/identity/usecase"
)

type identityAccounts struct {
	accounts *accounts.Module
}

var _ identityusecase.Accounts = identityAccounts{}

func (a identityAccounts) SignIn(
	ctx context.Context, provider string, profile identityusecase.Profile,
) (uuid.UUID, error) {
	user, err := a.accounts.SignIn(ctx, accountsdomain.ExternalProfile{
		Provider: provider,
		Subject:  profile.Subject,
		Email:    profile.Email,
		Name:     profile.Name,
		Picture:  profile.Picture,
	})
	if errors.Is(err, accountsdomain.ErrBlocked) {
		return uuid.UUID{}, fmt.Errorf("%w: %w", identitydomain.ErrLoginRejected, err)
	}

	if err != nil {
		return uuid.UUID{}, err
	}

	return user.ID, nil
}

func (a identityAccounts) Standing(ctx context.Context, userID uuid.UUID) (identityusecase.Standing, error) {
	user, err := a.accounts.Get(ctx, userID)
	if errors.Is(err, accountsdomain.ErrNotFound) {
		return identityusecase.Standing{}, identitydomain.ErrNotFound
	}

	if err != nil {
		return identityusecase.Standing{}, err
	}

	return identityusecase.Standing{Role: string(user.Role), Blocked: user.Blocked()}, nil
}
