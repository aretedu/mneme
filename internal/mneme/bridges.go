package mneme

import (
	"context"
	"fmt"
	"slices"
	"uuid"

	"github.com/aretedu/mneme/internal/admin"
	"github.com/aretedu/mneme/internal/admin/visits"
	"github.com/aretedu/mneme/internal/assistant"
	"github.com/aretedu/mneme/internal/billing"
	"github.com/aretedu/mneme/internal/cards"
	registry "github.com/aretedu/mneme/internal/cards/registry/usecase"
	"github.com/aretedu/mneme/internal/drive"
	drivefiles "github.com/aretedu/mneme/internal/drive/files/usecase"
	accounts "github.com/aretedu/mneme/internal/users/accounts/usecase"
)

type userData struct {
	billing   *billing.Group
	cards     *cards.Group
	assistant *assistant.Group
	drive     *drive.Group
	admin     *admin.Group
}

func (u *userData) DeleteUserData(ctx context.Context, userID uuid.UUID) error {
	for _, owner := range []interface {
		DeleteUserData(ctx context.Context, userID uuid.UUID) error
	}{u.billing, u.cards, u.assistant, u.drive} {
		if err := owner.DeleteUserData(ctx, userID); err != nil {
			return err
		}
	}

	if u.admin != nil {
		return u.admin.DeleteUserData(ctx, userID)
	}

	return nil
}

type fileOwners struct {
	cards *cards.Group
}

var _ drivefiles.Owners = (*fileOwners)(nil)

func (o *fileOwners) Release(ctx context.Context, service string, ownerID uuid.UUID, fileIDs []uuid.UUID) error {
	if service != cards.FileService || o.cards == nil {
		return fmt.Errorf("no file owner %q", service)
	}

	if _, err := o.cards.ReleaseFiles(ctx, ownerID, fileIDs); err != nil {
		return fmt.Errorf("release files: %w", err)
	}

	return nil
}

type storagePlans struct {
	billing *billing.Group
}

var _ drivefiles.Plans = storagePlans{}

func (p storagePlans) QuotaBytes(ctx context.Context, ownerID uuid.UUID) (int64, error) {
	e, err := p.billing.Entitlements(ctx, ownerID)
	if err != nil {
		return 0, fmt.Errorf("get entitlements: %w", err)
	}

	return e.Limits.StorageBytes, nil
}

func aiBudget(b *billing.Group) func(ctx context.Context, userID uuid.UUID) (int64, error) {
	return func(ctx context.Context, userID uuid.UUID) (int64, error) {
		e, err := b.Entitlements(ctx, userID)
		if err != nil {
			return 0, err
		}

		return e.Limits.AIDailyMicros, nil
	}
}

type visitorNames struct {
	accounts *accounts.Service
}

var _ visits.Names = visitorNames{}

func (n visitorNames) Names(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	out := make(map[uuid.UUID]string, len(ids))

	for chunk := range slices.Chunk(ids, accounts.MaxBatch) {
		users, err := n.accounts.BatchGet(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("batch get users: %w", err)
		}

		for _, user := range users {
			out[user.ID] = user.DisplayName
		}
	}

	return out, nil
}

type authors struct {
	accounts *accounts.Service
}

var _ registry.Authors = authors{}

func (a authors) Lookup(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]registry.Author, error) {
	users, err := a.accounts.BatchGet(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("batch get users: %w", err)
	}

	out := make(map[uuid.UUID]registry.Author, len(users))
	for _, user := range users {
		out[user.ID] = registry.Author{ID: user.ID, DisplayName: user.DisplayName, AvatarURL: user.AvatarURL}
	}

	return out, nil
}
