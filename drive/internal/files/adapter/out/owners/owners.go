package owners

import (
	"context"
	"fmt"
	"time"
	"uuid"

	drivev1 "github.com/aretedu/mneme-contracts/gen/go/mneme/drive/v1"
	"github.com/aretedu/mneme-drive/internal/files/usecase"
)

type Clients struct {
	clients map[string]drivev1.FileOwnerServiceClient
	timeout time.Duration
}

var _ usecase.Owners = Clients{}

func NewClients(clients map[string]drivev1.FileOwnerServiceClient, timeout time.Duration) Clients {
	return Clients{clients: clients, timeout: timeout}
}

func (c Clients) Release(ctx context.Context, service string, ownerID uuid.UUID, fileIDs []uuid.UUID) error {
	client, ok := c.clients[service]
	if !ok {
		return fmt.Errorf("no owner service configured for %q", service)
	}

	ids := make([]string, 0, len(fileIDs))
	for _, id := range fileIDs {
		ids = append(ids, id.String())
	}

	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	request := &drivev1.ReleaseFilesRequest{OwnerId: ownerID.String(), FileIds: ids}
	if _, err := client.ReleaseFiles(ctx, request); err != nil {
		return fmt.Errorf("release files: %w", err)
	}

	return nil
}
