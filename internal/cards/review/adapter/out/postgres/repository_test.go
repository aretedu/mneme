package postgres_test

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/cards/review/adapter/out/postgres"
	"github.com/aretedu/mneme/internal/cards/review/domain"
	"github.com/aretedu/mneme/kit/pgtest"
)

const testDatabaseURLEnv = "MNEME_REVIEW_TEST_DATABASE_URL"

var (
	base  = time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	owner = uuid.NewV7()
)

func newDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	return pgtest.New(t, testDatabaseURLEnv, "review", "migrations")
}

func newRepository(t *testing.T) *postgres.Repository {
	t.Helper()
	return postgres.NewRepository(newDatabase(t))
}

func record(t *testing.T, repo *postgres.Repository, before, after domain.State, grade domain.Grade) error {
	t.Helper()
	return repo.Record(context.Background(), after, domain.NewLogEntry(uuid.NewV7(), before, after, grade, domain.AlgorithmSM2))
}

func countLog(t *testing.T, db *pgxpool.Pool, userID, cardID uuid.UUID) int {
	t.Helper()

	var n int
	err := db.QueryRow(context.Background(), "SELECT count(*) FROM review_log WHERE user_id = $1 AND card_id = $2", userID, cardID).Scan(&n)
	require.NoError(t, err)

	return n
}

func answered(t *testing.T, userID, cardID uuid.UUID, grade domain.Grade, at time.Time) domain.State {
	t.Helper()

	state := domain.NewState(userID, cardID)
	require.NoError(t, state.Answer(grade, at))

	return state
}

func TestRepositorySaveFindAndOverwrite(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	cardID := uuid.NewV7()

	_, ok, err := repo.Find(ctx, owner, cardID)
	require.NoError(t, err)
	require.False(t, ok)

	state := answered(t, owner, cardID, domain.GradeGood, base)
	require.NoError(t, record(t, repo, domain.NewState(owner, cardID), state, domain.GradeGood))

	got, ok, err := repo.Find(ctx, owner, cardID)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, state, got)

	before := state
	require.NoError(t, state.Answer(domain.GradeAgain, base.Add(24*time.Hour)))
	require.NoError(t, record(t, repo, before, state, domain.GradeAgain))

	got, ok, err = repo.Find(ctx, owner, cardID)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, state, got)
}

func TestRepositoryListAndDeleteByCards(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	stranger := uuid.NewV7()
	first := answered(t, owner, uuid.NewV7(), domain.GradeGood, base)
	second := answered(t, owner, uuid.NewV7(), domain.GradeHard, base)
	untouched := answered(t, owner, uuid.NewV7(), domain.GradeEasy, base)

	foreign := answered(t, stranger, first.CardID, domain.GradeGood, base)
	for _, state := range []domain.State{first, second, untouched, foreign} {
		require.NoError(t, record(t, repo, domain.NewState(state.UserID, state.CardID), state, domain.GradeGood))
	}

	got, err := repo.ListByCards(ctx, owner, []uuid.UUID{first.CardID, second.CardID, uuid.NewV7()})
	require.NoError(t, err)
	require.ElementsMatch(t, []domain.State{first, second}, got)

	empty, err := repo.ListByCards(ctx, owner, []uuid.UUID{})
	require.NoError(t, err)
	require.NotNil(t, empty)
	require.Empty(t, empty)

	require.NoError(t, repo.DeleteByCards(ctx, owner, []uuid.UUID{first.CardID, second.CardID}))

	got, err = repo.ListByCards(ctx, owner, []uuid.UUID{first.CardID, second.CardID, untouched.CardID})
	require.NoError(t, err)
	require.Equal(t, []domain.State{untouched}, got)

	kept, ok, err := repo.Find(ctx, stranger, foreign.CardID)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, foreign, kept)
}

func TestSchemaEnforcesStateRules(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	state := answered(t, owner, uuid.NewV7(), domain.GradeGood, base)
	state.Ease = 1.0

	require.Error(t, repo.Record(ctx, state, domain.NewLogEntry(uuid.NewV7(), domain.NewState(owner, state.CardID), state, domain.GradeGood, domain.AlgorithmSM2)))
}

func TestRepositoryRecordWritesLogAtomically(t *testing.T) {
	db := newDatabase(t)
	repo := postgres.NewRepository(db)
	ctx := context.Background()
	cardID := uuid.NewV7()
	fresh := domain.NewState(owner, cardID)
	first := answered(t, owner, cardID, domain.GradeGood, base)
	require.NoError(t, record(t, repo, fresh, first, domain.GradeGood))
	require.Equal(t, 1, countLog(t, db, owner, cardID))

	second := first
	require.NoError(t, second.Answer(domain.GradeEasy, base.Add(24*time.Hour)))
	err := repo.Record(ctx, second, domain.NewLogEntry(uuid.NewV7(), first, second, domain.Grade(0), domain.AlgorithmSM2))

	require.Error(t, err)
	require.Equal(t, 1, countLog(t, db, owner, cardID))
	stored, ok, err := repo.Find(ctx, owner, cardID)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, first, stored)
}

func TestRepositoryDeleteByCardsRemovesLog(t *testing.T) {
	db := newDatabase(t)
	repo := postgres.NewRepository(db)
	ctx := context.Background()

	gone, kept := uuid.NewV7(), uuid.NewV7()
	for _, cardID := range []uuid.UUID{gone, kept} {
		require.NoError(t, record(t, repo, domain.NewState(owner, cardID), answered(t, owner, cardID, domain.GradeGood, base), domain.GradeGood))
	}

	require.NoError(t, repo.DeleteByCards(ctx, owner, []uuid.UUID{gone}))

	require.Zero(t, countLog(t, db, owner, gone))
	require.Equal(t, 1, countLog(t, db, owner, kept))
}

func at(t *testing.T, repo *postgres.Repository, cardID uuid.UUID, grades []domain.Grade, when ...time.Time) {
	t.Helper()

	state := domain.NewState(owner, cardID)
	for i, grade := range grades {
		before := state
		require.NoError(t, state.Answer(grade, when[i]))
		require.NoError(t, record(t, repo, before, state, grade))
	}
}

func TestRepositoryCountIntroduced(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	yesterday, today, other := uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	at(t, repo, yesterday, []domain.Grade{domain.GradeGood, domain.GradeGood}, base.Add(-24*time.Hour), base.Add(time.Hour))
	at(t, repo, today, []domain.Grade{domain.GradeAgain, domain.GradeGood}, base.Add(time.Hour), base.Add(2*time.Hour))
	at(t, repo, other, []domain.Grade{domain.GradeGood}, base.Add(time.Hour))

	n, err := repo.CountIntroduced(ctx, owner, []uuid.UUID{yesterday, today}, base)
	require.NoError(t, err)
	require.Equal(t, 1, n)

	n, err = repo.CountIntroduced(ctx, owner, []uuid.UUID{yesterday, today, other}, base)
	require.NoError(t, err)
	require.Equal(t, 2, n)

	n, err = repo.CountIntroduced(ctx, uuid.NewV7(), []uuid.UUID{today}, base)
	require.NoError(t, err)
	require.Zero(t, n)
}

func TestRepositoryDailyGroupsByLocalDay(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	kyiv, err := time.LoadLocation("Europe/Kyiv")
	require.NoError(t, err)
	first, second := uuid.NewV7(), uuid.NewV7()
	lateUTC := time.Date(2026, 11, 3, 22, 30, 0, 0, time.UTC)
	at(t, repo, first, []domain.Grade{domain.GradeGood, domain.GradeAgain}, base, lateUTC)
	at(t, repo, second, []domain.Grade{domain.GradeEasy}, base)

	utcDays, err := repo.Daily(ctx, owner, nil, base.Add(-48*time.Hour), time.UTC)
	require.NoError(t, err)
	require.Len(t, utcDays, 1)
	require.Equal(t, domain.DayStats{Day: time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC), Reviews: 3, Again: 1, NewCards: 2, MatureReviews: 1, MatureAgain: 1}, utcDays[0])

	kyivDays, err := repo.Daily(ctx, owner, nil, base.Add(-48*time.Hour), kyiv)
	require.NoError(t, err)
	require.Len(t, kyivDays, 2)
	require.True(t, time.Date(2026, 11, 3, 0, 0, 0, 0, kyiv).Equal(kyivDays[0].Day))
	require.Equal(t, 2, kyivDays[0].Reviews)
	require.True(t, time.Date(2026, 11, 4, 0, 0, 0, 0, kyiv).Equal(kyivDays[1].Day))
	require.Equal(t, 1, kyivDays[1].MatureAgain)

	onlySecond, err := repo.Daily(ctx, owner, []uuid.UUID{second}, base.Add(-48*time.Hour), time.UTC)
	require.NoError(t, err)
	require.Len(t, onlySecond, 1)
	require.Equal(t, 1, onlySecond[0].Reviews)

	none, err := repo.Daily(ctx, owner, []uuid.UUID{}, base.Add(-48*time.Hour), time.UTC)
	require.NoError(t, err)
	require.Empty(t, none)

	later, err := repo.Daily(ctx, owner, nil, lateUTC, time.UTC)
	require.NoError(t, err)
	require.Len(t, later, 1)
	require.Equal(t, 1, later[0].Reviews)
}

func TestRepositoryKeepsSchedulingFieldsAndRestores(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	before := domain.NewState(owner, uuid.NewV7())
	state, err := domain.Review(before, domain.GradeGood, base, domain.Settings{Algorithm: domain.AlgorithmFSRS, RetireAfter: 1, Retention: 0.9})
	require.NoError(t, err)
	require.True(t, state.IsRetired())
	require.NoError(t, repo.Record(ctx, state, domain.NewLogEntry(uuid.NewV7(), before, state, domain.GradeGood, domain.AlgorithmFSRS)))

	got, ok, err := repo.Find(ctx, owner, state.CardID)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, state, got)

	restored, err := repo.Restore(ctx, owner, state.CardID)
	require.NoError(t, err)
	require.True(t, restored)
	got, _, err = repo.Find(ctx, owner, state.CardID)
	require.NoError(t, err)
	require.False(t, got.IsRetired())
	require.Zero(t, got.Streak)

	missing, err := repo.Restore(ctx, owner, uuid.NewV7())
	require.NoError(t, err)
	require.False(t, missing)
}

func TestRepositorySettings(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	deck := uuid.NewV7()

	_, ok, err := repo.Settings(ctx, owner, deck)
	require.NoError(t, err)
	require.False(t, ok)

	first := domain.Settings{Algorithm: domain.AlgorithmLeitner, RetireAfter: 3, Retention: 0.85}
	require.NoError(t, repo.SaveSettings(ctx, owner, deck, first, base))
	second := domain.Settings{Algorithm: domain.AlgorithmAuto, RetireAfter: 0, Retention: 0.9}
	require.NoError(t, repo.SaveSettings(ctx, owner, deck, second, base.Add(time.Hour)))

	got, ok, err := repo.Settings(ctx, owner, deck)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, second, got)

	require.Error(t, repo.SaveSettings(ctx, owner, deck, domain.Settings{Algorithm: "anki", Retention: 0.9}, base))

	require.NoError(t, repo.DeleteSettings(ctx, owner, deck))
	_, ok, err = repo.Settings(ctx, owner, deck)
	require.NoError(t, err)
	require.False(t, ok)
}

func TestRepositoryLogAndTotals(t *testing.T) {
	repo := newRepository(t)
	ctx := context.Background()
	user := uuid.NewV7()

	total, last, err := repo.Totals(ctx, user)
	require.NoError(t, err)
	require.Zero(t, total)
	require.True(t, last.IsZero())

	card := uuid.NewV7()
	at(t, repo, card, []domain.Grade{domain.GradeGood, domain.GradeAgain}, base, base.Add(time.Hour))

	total, last, err = repo.Totals(ctx, owner)
	require.NoError(t, err)
	require.EqualValues(t, 2, total)
	require.Equal(t, base.Add(time.Hour), last)

	entries, err := repo.Log(ctx, owner, base.Add(2*time.Hour), 10)
	require.NoError(t, err)
	require.Len(t, entries, 2)
	require.Equal(t, domain.GradeAgain, entries[0].Grade)
	require.Equal(t, card, entries[0].CardID)

	older, err := repo.Log(ctx, owner, entries[0].ReviewedAt, 10)
	require.NoError(t, err)
	require.Len(t, older, 1)
	require.Equal(t, domain.GradeGood, older[0].Grade)
}
