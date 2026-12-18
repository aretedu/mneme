package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	dbgen "github.com/aretedu/mneme/internal/cards/review/adapter/out/postgres/sqlc"
	"github.com/aretedu/mneme/internal/cards/review/domain"
)

const allSteps = 1 << 20

type stateJSON struct {
	Ease         float64   `json:"ease"`
	IntervalDays int       `json:"intervalDays"`
	Repetitions  int       `json:"repetitions"`
	Lapses       int       `json:"lapses"`
	Stability    float64   `json:"stability"`
	Difficulty   float64   `json:"difficulty"`
	Streak       int       `json:"streak"`
	Reviews      int       `json:"reviews"`
	DueAt        time.Time `json:"dueAt"`
	ReviewedAt   time.Time `json:"reviewedAt"`
	RetiredAt    time.Time `json:"retiredAt"`
}

func (r *Repository) FindSession(ctx context.Context, userID, deckID uuid.UUID) (domain.Session, bool, error) {
	row, err := r.queries.GetReviewSession(ctx, dbgen.GetReviewSessionParams{UserID: userID, DeckID: deckID})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Session{}, false, nil
	}

	if err != nil {
		return domain.Session{}, false, fmt.Errorf("select review session: %w", err)
	}

	return domain.Session{
		UserID:    row.UserID,
		DeckID:    row.DeckID,
		Kind:      domain.SessionKind(row.Kind),
		Cards:     row.Cards,
		Repeats:   row.Repeats,
		Reviewed:  int(row.Reviewed),
		Steps:     int(row.Steps),
		Version:   int(row.Version),
		StartedAt: row.StartedAt.UTC(),
		UpdatedAt: row.UpdatedAt.UTC(),
	}, true, nil
}

func (r *Repository) StartSession(ctx context.Context, s domain.Session) error {
	return r.inTx(ctx, func(q *dbgen.Queries) error {
		err := q.DeleteReviewSession(ctx, dbgen.DeleteReviewSessionParams{UserID: s.UserID, DeckID: s.DeckID})
		if err != nil {
			return fmt.Errorf("delete review session: %w", err)
		}

		err = q.InsertReviewSession(ctx, dbgen.InsertReviewSessionParams{
			UserID:    s.UserID,
			DeckID:    s.DeckID,
			Kind:      string(s.Kind),
			Cards:     s.Cards,
			Repeats:   s.Repeats,
			Reviewed:  int32(s.Reviewed),
			Steps:     int32(s.Steps),
			Version:   int32(s.Version),
			StartedAt: s.StartedAt,
			UpdatedAt: s.UpdatedAt,
		})
		if err != nil {
			return fmt.Errorf("insert review session: %w", err)
		}

		return nil
	})
}

func (r *Repository) SaveSession(ctx context.Context, s domain.Session) error {
	return saveSession(ctx, r.queries, s)
}

func (r *Repository) RecordStep(
	ctx context.Context, state domain.State, entry domain.LogEntry, s domain.Session, step domain.Step,
) error {
	return r.inTx(ctx, func(q *dbgen.Queries) error {
		if err := record(ctx, q, state, entry); err != nil {
			return err
		}

		if err := saveSession(ctx, q, s); err != nil {
			return err
		}

		before, err := encodeBefore(step)
		if err != nil {
			return err
		}

		err = q.InsertReviewSessionStep(ctx, dbgen.InsertReviewSessionStepParams{
			UserID:          s.UserID,
			DeckID:          s.DeckID,
			Seq:             int32(step.Seq),
			CardID:          step.CardID,
			LogID:           step.LogID,
			Before:          before,
			AfterReviewedAt: step.AfterReviewedAt,
			Requeued:        step.Requeued,
			Repeats:         step.Repeats,
			Reviewed:        int32(step.Reviewed),
		})
		if err != nil {
			return fmt.Errorf("insert review session step: %w", err)
		}

		return nil
	})
}

func (r *Repository) Steps(ctx context.Context, userID, deckID uuid.UUID, limit int) ([]domain.Step, error) {
	rows, err := r.queries.ListReviewSessionSteps(ctx, dbgen.ListReviewSessionStepsParams{
		UserID: userID, DeckID: deckID, RowLimit: int32(min(limit, allSteps)),
	})
	if err != nil {
		return nil, fmt.Errorf("select review session steps: %w", err)
	}

	steps := make([]domain.Step, 0, len(rows))
	for _, row := range rows {
		step, err := toStep(row)
		if err != nil {
			return nil, err
		}

		steps = append(steps, step)
	}

	return steps, nil
}

func (r *Repository) UndoStep(ctx context.Context, s domain.Session, step domain.Step) error {
	return r.inTx(ctx, func(q *dbgen.Queries) error {
		if err := revert(ctx, q, s.UserID, step); err != nil {
			return err
		}

		if err := q.DeleteReviewSessionStep(ctx, dbgen.DeleteReviewSessionStepParams{
			UserID: s.UserID, DeckID: s.DeckID, Seq: int32(step.Seq),
		}); err != nil {
			return fmt.Errorf("delete review session step: %w", err)
		}

		return saveSession(ctx, q, s)
	})
}

func (r *Repository) RevertSession(ctx context.Context, userID, deckID uuid.UUID, steps []domain.Step) error {
	return r.inTx(ctx, func(q *dbgen.Queries) error {
		for _, step := range steps {
			if err := revert(ctx, q, userID, step); err != nil {
				return err
			}
		}

		err := q.DeleteReviewSession(ctx, dbgen.DeleteReviewSessionParams{UserID: userID, DeckID: deckID})
		if err != nil {
			return fmt.Errorf("delete review session: %w", err)
		}

		return nil
	})
}

func (r *Repository) DeleteSession(ctx context.Context, userID, deckID uuid.UUID) error {
	if err := r.queries.DeleteReviewSession(ctx, dbgen.DeleteReviewSessionParams{
		UserID: userID, DeckID: deckID,
	}); err != nil {
		return fmt.Errorf("delete review session: %w", err)
	}

	return nil
}

func revert(ctx context.Context, q *dbgen.Queries, userID uuid.UUID, step domain.Step) error {
	row, err := q.GetReviewState(ctx, dbgen.GetReviewStateParams{UserID: userID, CardID: step.CardID})

	found := true
	if errors.Is(err, pgx.ErrNoRows) {
		found = false
	} else if err != nil {
		return fmt.Errorf("select review state: %w", err)
	}

	var current domain.State
	if found {
		current = toDomain(row)
	}

	if !step.Revertible(current, found) {
		return nil
	}

	if step.HadState {
		if err := upsertState(ctx, q, step.Before); err != nil {
			return err
		}
	} else if err := q.DeleteReviewState(ctx, dbgen.DeleteReviewStateParams{
		UserID: userID, CardID: step.CardID,
	}); err != nil {
		return fmt.Errorf("delete review state: %w", err)
	}

	err = q.DeleteReviewLogEntry(ctx, dbgen.DeleteReviewLogEntryParams{UserID: userID, ID: step.LogID})
	if err != nil {
		return fmt.Errorf("delete review log entry: %w", err)
	}

	return nil
}

func saveSession(ctx context.Context, q *dbgen.Queries, s domain.Session) error {
	n, err := q.UpdateReviewSession(ctx, dbgen.UpdateReviewSessionParams{
		UserID:          s.UserID,
		DeckID:          s.DeckID,
		Cards:           s.Cards,
		Repeats:         s.Repeats,
		Reviewed:        int32(s.Reviewed),
		Steps:           int32(s.Steps),
		UpdatedAt:       s.UpdatedAt,
		ExpectedVersion: int32(s.Version),
	})
	if err != nil {
		return fmt.Errorf("update review session: %w", err)
	}

	if n == 0 {
		return domain.ErrSessionStale
	}

	return nil
}

func encodeBefore(step domain.Step) ([]byte, error) {
	if !step.HadState {
		return nil, nil
	}

	s := step.Before

	raw, err := json.Marshal(stateJSON{
		Ease: s.Ease, IntervalDays: s.IntervalDays, Repetitions: s.Repetitions, Lapses: s.Lapses,
		Stability: s.Stability, Difficulty: s.Difficulty, Streak: s.Streak, Reviews: s.Reviews,
		DueAt: s.DueAt, ReviewedAt: s.ReviewedAt, RetiredAt: s.RetiredAt,
	})
	if err != nil {
		return nil, fmt.Errorf("encode review state: %w", err)
	}

	return raw, nil
}

func toStep(row dbgen.ReviewSessionStep) (domain.Step, error) {
	step := domain.Step{
		Seq:             int(row.Seq),
		CardID:          row.CardID,
		LogID:           row.LogID,
		AfterReviewedAt: row.AfterReviewedAt.UTC(),
		Requeued:        row.Requeued,
		Repeats:         row.Repeats,
		Reviewed:        int(row.Reviewed),
	}

	if row.Before == nil {
		return step, nil
	}

	var s stateJSON
	if err := json.Unmarshal(row.Before, &s); err != nil {
		return domain.Step{}, fmt.Errorf("decode review state: %w", err)
	}

	step.HadState = true
	step.Before = domain.State{
		UserID: row.UserID, CardID: row.CardID, Ease: s.Ease, IntervalDays: s.IntervalDays,
		Repetitions: s.Repetitions, Lapses: s.Lapses, Stability: s.Stability, Difficulty: s.Difficulty,
		Streak: s.Streak, Reviews: s.Reviews, DueAt: s.DueAt.UTC(), ReviewedAt: s.ReviewedAt.UTC(),
		RetiredAt: s.RetiredAt.UTC(),
	}

	return step, nil
}
