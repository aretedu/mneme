package app

import (
	"context"
	"fmt"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	decksdomain "github.com/aretedu/mneme-cards/internal/decks/domain"
	"github.com/aretedu/mneme-cards/internal/transfer/format"
	transferusecase "github.com/aretedu/mneme-cards/internal/transfer/usecase"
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

func TestAgentErrors(t *testing.T) {
	for err, code := range map[error]codes.Code{
		&format.Error{Problems: []string{"card 1: answer is empty"}}: codes.InvalidArgument,
		transferusecase.ErrNotFound:                                  codes.NotFound,
		fmt.Errorf("x: %w", decksdomain.ErrNotFound):                 codes.NotFound,
		transferusecase.ErrStale:                                     codes.Aborted,
		transferusecase.ErrStorageFull:                               codes.ResourceExhausted,
		context.DeadlineExceeded:                                     codes.DeadlineExceeded,
	} {
		require.Equal(t, code, status.Code(agentError(err)), err.Error())
	}

	require.Nil(t, agentError(nil))
	require.Contains(t, status.Convert(agentError(&format.Error{Problems: []string{"card 1: answer is empty"}})).Message(), "card 1")
}

func TestParseIDs(t *testing.T) {
	user, deck := uuid.NewV7(), uuid.NewV7()
	gotUser, gotDeck, err := parseIDs(user.String(), deck.String(), true)
	require.NoError(t, err)
	require.Equal(t, user, gotUser)
	require.Equal(t, deck, gotDeck)
	_, gotDeck, err = parseIDs(user.String(), "", false)
	require.NoError(t, err)
	require.Equal(t, uuid.Nil(), gotDeck)
	_, _, err = parseIDs("nope", deck.String(), true)
	require.Equal(t, codes.InvalidArgument, status.Code(err))
	_, _, err = parseIDs(user.String(), "", true)
	require.Equal(t, codes.InvalidArgument, status.Code(err))
}
