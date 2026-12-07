package app

import (
	"context"
	"fmt"
	"time"
	"uuid"

	assistantv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/assistant/v1"
	audiov1 "github.com/aretedu/mneme-contracts/gen/go/mneme/audio/v1"
	billingv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/billing/v1"
	cardsv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/cards/v1"
	drivev1 "github.com/aretedu/mneme-contracts/gen/go/mneme/drive/v1"
	poetryv1 "github.com/aretedu/mneme-contracts/gen/go/mneme/poetry/v1"
	"github.com/aretedu/mneme-users/internal/accounts"
	accountsdomain "github.com/aretedu/mneme-users/internal/accounts/domain"
	identityusecase "github.com/aretedu/mneme-users/internal/identity/usecase"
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
	if err != nil {
		return uuid.UUID{}, err
	}

	return user.ID, nil
}

type cardsData struct {
	client  cardsv1.UserDataServiceClient
	timeout time.Duration
}

func (c cardsData) Delete(ctx context.Context, userID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	if _, err := c.client.DeleteUserData(ctx, &cardsv1.DeleteUserDataRequest{UserId: userID.String()}); err != nil {
		return fmt.Errorf("delete cards data: %w", err)
	}

	return nil
}

type driveData struct {
	client  drivev1.UserDataServiceClient
	timeout time.Duration
}

func (d driveData) Delete(ctx context.Context, userID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, d.timeout)
	defer cancel()

	if _, err := d.client.DeleteUserData(ctx, &drivev1.DeleteUserDataRequest{UserId: userID.String()}); err != nil {
		return fmt.Errorf("delete drive data: %w", err)
	}

	return nil
}

type audioData struct {
	client  audiov1.UserDataServiceClient
	timeout time.Duration
}

func (a audioData) Delete(ctx context.Context, userID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, a.timeout)
	defer cancel()

	if _, err := a.client.DeleteUserData(ctx, &audiov1.DeleteUserDataRequest{UserId: userID.String()}); err != nil {
		return fmt.Errorf("delete audio data: %w", err)
	}

	return nil
}

type poetryData struct {
	client  poetryv1.UserDataServiceClient
	timeout time.Duration
}

func (p poetryData) Delete(ctx context.Context, userID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()

	if _, err := p.client.DeleteUserData(ctx, &poetryv1.DeleteUserDataRequest{UserId: userID.String()}); err != nil {
		return fmt.Errorf("delete poetry data: %w", err)
	}

	return nil
}

type assistantData struct {
	client  assistantv1.UserDataServiceClient
	timeout time.Duration
}

func (a assistantData) Delete(ctx context.Context, userID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, a.timeout)
	defer cancel()

	if _, err := a.client.DeleteUserData(ctx, &assistantv1.DeleteUserDataRequest{UserId: userID.String()}); err != nil {
		return fmt.Errorf("delete assistant data: %w", err)
	}

	return nil
}

type billingData struct {
	client  billingv1.UserDataServiceClient
	timeout time.Duration
}

func (b billingData) Delete(ctx context.Context, userID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, b.timeout)
	defer cancel()

	if _, err := b.client.DeleteUserData(ctx, &billingv1.DeleteUserDataRequest{UserId: userID.String()}); err != nil {
		return fmt.Errorf("delete billing data: %w", err)
	}

	return nil
}
