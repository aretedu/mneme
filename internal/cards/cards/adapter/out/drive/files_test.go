package drive

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/cards/cards/domain"
	"github.com/aretedu/mneme/internal/drive/client"
)

func TestMapError(t *testing.T) {
	require.NoError(t, mapError(nil))
	require.ErrorIs(t, mapError(client.ErrNotFound), domain.ErrImageNotFound)
	require.ErrorIs(t, mapError(client.ErrQuota), domain.ErrStorageFull)
	require.ErrorIs(t, mapError(&client.RejectedError{Message: "bad type"}), domain.ErrImageRejected)
	boom := errors.New("boom")
	require.ErrorIs(t, mapError(boom), boom)
}
