package mneme

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/assistant/deckops"
	decksdomain "github.com/aretedu/mneme/internal/cards/decks/domain"
	"github.com/aretedu/mneme/internal/cards/transfer/format"
	transferusecase "github.com/aretedu/mneme/internal/cards/transfer/usecase"
)

func TestFolderPaths(t *testing.T) {
	root, child, grandchild := uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	loopA, loopB := uuid.NewV7(), uuid.NewV7()
	paths := folderPaths([]decksdomain.Folder{
		{ID: grandchild, ParentID: &child, Name: "Дієслова"},
		{ID: root, Name: "Мови"},
		{ID: child, ParentID: &root, Name: "Англійська"},
		{ID: loopA, ParentID: &loopB, Name: "a"},
		{ID: loopB, ParentID: &loopA, Name: "b"},
	})

	require.Equal(t, "Мови", paths[root])
	require.Equal(t, "Мови / Англійська / Дієслова", paths[grandchild])
	require.Equal(t, "b / a", paths[loopA])
}

func TestAgentErrorsBecomeRefusals(t *testing.T) {
	for err, want := range map[error]deckops.RefusalError{
		&format.Error{Problems: []string{"card 1: answer is empty"}}: {Message: "card 1: answer is empty"},
		transferusecase.ErrNotFound:                                  {Message: notFoundMessage},
		fmt.Errorf("x: %w", decksdomain.ErrNotFound):                 {Message: notFoundMessage},
		transferusecase.ErrStale:                                     {Message: staleMessage, Stale: true},
		transferusecase.ErrStorageFull:                               {Message: transferusecase.ErrStorageFull.Error()},
	} {
		refusal, ok := errors.AsType[*deckops.RefusalError](agentError(err))
		require.True(t, ok, err.Error())
		require.Contains(t, refusal.Message, want.Message)
		require.Equal(t, want.Stale, refusal.Stale)
	}

	require.NoError(t, agentError(nil))

	_, ok := errors.AsType[*deckops.RefusalError](agentError(context.DeadlineExceeded))
	require.False(t, ok)
	require.ErrorIs(t, agentError(context.DeadlineExceeded), context.DeadlineExceeded)
}

func TestParseDeck(t *testing.T) {
	deck := uuid.NewV7()

	got, err := parseDeck(deck.String(), true)
	require.NoError(t, err)
	require.Equal(t, deck, got)

	got, err = parseDeck("", false)
	require.NoError(t, err)
	require.Equal(t, uuid.Nil(), got)

	for _, raw := range []string{"nope", ""} {
		_, err = parseDeck(raw, true)
		_, ok := errors.AsType[*deckops.RefusalError](err)
		require.True(t, ok, raw)
	}
}
