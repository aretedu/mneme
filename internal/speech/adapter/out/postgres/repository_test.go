package postgres_test

import (
	"context"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-audio/internal/speech/adapter/out/postgres"
	"github.com/aretedu/mneme-audio/internal/speech/domain"
	"github.com/aretedu/mneme-kit/pgtest"
)

const testDatabaseURLEnv = "MNEME_AUDIO_TEST_DATABASE_URL"

var base = time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC)

func clip(owner uuid.UUID, hash, subject string) domain.Clip {
	return domain.Clip{ID: uuid.NewV7(), OwnerID: owner, Hash: strings.Repeat(hash, 64)[:64], FileID: uuid.NewV7(), Subject: subject, VoiceID: "uk-lada", Text: "t", DurationMs: 10, Size: 5, CreatedAt: base}
}

func TestCharacters(t *testing.T) {
	repo := postgres.NewRepository(pgtest.New(t, testDatabaseURLEnv, "audio", "migrations"))
	ctx := context.Background()
	owner := uuid.NewV7()
	c, err := domain.NewCharacter(uuid.NewV7(), owner, "Бабуся", "uk-tetiana", domain.Params{Speed: 0.85, Pitch: -1, Pause: 0.4, Expressiveness: 0.5}, base)
	require.NoError(t, err)

	require.NoError(t, repo.InsertCharacter(ctx, c))
	got, err := repo.GetCharacter(ctx, owner, c.ID)
	require.NoError(t, err)
	require.Equal(t, c, got)
	_, err = repo.GetCharacter(ctx, uuid.NewV7(), c.ID)
	require.ErrorIs(t, err, domain.ErrNotFound)

	require.NoError(t, c.Edit("Дідусь", "uk-mykyta", domain.DefaultParams(), base.Add(time.Hour)))
	require.NoError(t, repo.UpdateCharacter(ctx, c))
	list, err := repo.ListCharacters(ctx, owner)
	require.NoError(t, err)
	require.Equal(t, []domain.Character{c}, list)
	n, err := repo.CountCharacters(ctx, owner)
	require.NoError(t, err)
	require.Equal(t, 1, n)

	require.NoError(t, repo.DeleteCharacter(ctx, owner, c.ID))
	require.ErrorIs(t, repo.DeleteCharacter(ctx, owner, c.ID), domain.ErrNotFound)
}

func TestClipsReplaceBySubjectAndRelease(t *testing.T) {
	repo := postgres.NewRepository(pgtest.New(t, testDatabaseURLEnv, "audio", "migrations"))
	ctx := context.Background()
	owner := uuid.NewV7()
	first := clip(owner, "a", "cards/1/front")
	second := clip(owner, "b", "cards/1/front")
	loose := clip(owner, "c", "")

	replaced, err := repo.InsertClip(ctx, first)
	require.NoError(t, err)
	require.Empty(t, replaced)
	replaced, err = repo.InsertClip(ctx, second)
	require.NoError(t, err)
	require.Equal(t, []domain.Clip{first}, replaced)
	_, err = repo.InsertClip(ctx, loose)
	require.NoError(t, err)

	dup := clip(owner, "b", "")
	_, err = repo.InsertClip(ctx, dup)
	require.ErrorIs(t, err, domain.ErrConflict)

	found, err := repo.FindClip(ctx, owner, second.Hash)
	require.NoError(t, err)
	require.Equal(t, second, found)
	_, err = repo.FindClip(ctx, owner, first.Hash)
	require.ErrorIs(t, err, domain.ErrNotFound)

	released, err := repo.ReleaseFiles(ctx, owner, []uuid.UUID{second.FileID, uuid.NewV7()})
	require.NoError(t, err)
	require.Equal(t, 1, released)

	characters, clips, err := repo.DeleteOwner(ctx, owner)
	require.NoError(t, err)
	require.Zero(t, characters)
	require.Equal(t, 1, clips)
}

func TestPublicCharacters(t *testing.T) {
	repo := postgres.NewRepository(pgtest.New(t, testDatabaseURLEnv, "audio", "migrations"))
	ctx := context.Background()
	owner := uuid.NewV7()
	a, err := domain.NewCharacter(uuid.NewV7(), owner, "Бабуся 100%", "uk-lada", domain.DefaultParams(), base)
	require.NoError(t, err)
	b, err := domain.NewCharacter(uuid.NewV7(), owner, "Дід", "uk-mykyta", domain.DefaultParams(), base)
	require.NoError(t, err)
	require.NoError(t, repo.InsertCharacter(ctx, a))
	require.NoError(t, repo.InsertCharacter(ctx, b))
	at := base.Add(time.Hour)
	require.NoError(t, repo.SetPublic(ctx, owner, a.ID, &at, at))
	require.ErrorIs(t, repo.SetPublic(ctx, uuid.NewV7(), b.ID, &at, at), domain.ErrNotFound)

	list, err := repo.ListPublic(ctx, "", 10, 0)
	require.NoError(t, err)
	require.Len(t, list, 1)
	require.True(t, list[0].Public())
	list, err = repo.ListPublic(ctx, "100%", 10, 0)
	require.NoError(t, err)
	require.Len(t, list, 1)
	list, err = repo.ListPublic(ctx, "0%Ба", 10, 0)
	require.NoError(t, err)
	require.Empty(t, list)

	_, err = repo.GetPublic(ctx, b.ID)
	require.ErrorIs(t, err, domain.ErrNotFound)
	require.NoError(t, repo.IncrementCopies(ctx, a.ID))
	got, err := repo.GetPublic(ctx, a.ID)
	require.NoError(t, err)
	require.Equal(t, 1, got.Copies)

	copied := got.CopyFor(uuid.NewV7(), uuid.NewV7(), at)
	require.NoError(t, repo.InsertCharacter(ctx, copied))
	mine, err := repo.GetCharacter(ctx, copied.OwnerID, copied.ID)
	require.NoError(t, err)
	require.Equal(t, owner, mine.Origin.AuthorID)

	require.NoError(t, repo.SetPublic(ctx, owner, a.ID, nil, at))
	list, err = repo.ListPublic(ctx, "", 10, 0)
	require.NoError(t, err)
	require.Empty(t, list)
}
