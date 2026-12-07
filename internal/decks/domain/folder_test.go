package domain_test

import (
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-cards/internal/decks/domain"
)

func chain(t *testing.T, n int) []domain.Folder {
	t.Helper()

	var (
		out    []domain.Folder
		parent *uuid.UUID
	)
	for i := range n {
		f, err := domain.NewFolder(uuid.NewV7(), uuid.NewV7(), "f", parent, time.Now())
		require.NoError(t, err, i)
		out = append(out, f)
		id := f.ID
		parent = &id
	}

	return out
}

func TestNewFolder(t *testing.T) {
	f, err := domain.NewFolder(uuid.NewV7(), uuid.NewV7(), "  Мови   іноземні ", nil, time.Now())
	require.NoError(t, err)
	require.Equal(t, "Мови іноземні", f.Name)

	_, err = domain.NewFolder(uuid.NewV7(), uuid.NewV7(), " ", nil, time.Now())
	require.ErrorIs(t, err, domain.ErrInvalid)
}

func TestCheckPlacement(t *testing.T) {
	folders := chain(t, 3)
	a, b, c := folders[0], folders[1], folders[2]
	fresh := uuid.NewV7()

	require.NoError(t, domain.CheckPlacement(folders, fresh, &c.ID))
	require.ErrorIs(t, domain.CheckPlacement(folders, a.ID, &c.ID), domain.ErrInvalid)
	require.ErrorIs(t, domain.CheckPlacement(folders, b.ID, &b.ID), domain.ErrInvalid)
	missing := uuid.NewV7()
	require.ErrorIs(t, domain.CheckPlacement(folders, fresh, &missing), domain.ErrFolderNotFound)
	require.NoError(t, domain.CheckPlacement(folders, a.ID, nil))
}

func TestCheckPlacementDepth(t *testing.T) {
	deep := chain(t, domain.MaxFolderDepth)
	last := deep[len(deep)-1].ID
	require.ErrorIs(t, domain.CheckPlacement(deep, uuid.NewV7(), &last), domain.ErrInvalid)

	other := chain(t, 3)
	parent := deep[3].ID
	require.ErrorIs(t, domain.CheckPlacement(append(deep, other...), other[0].ID, &parent), domain.ErrInvalid)
	shallow := deep[1].ID
	require.NoError(t, domain.CheckPlacement(append(deep, other...), other[0].ID, &shallow))
}
