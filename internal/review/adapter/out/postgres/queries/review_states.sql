-- name: GetReviewState :one
SELECT user_id, card_id, ease, interval_days, repetitions, lapses, due_at, reviewed_at
FROM review_states
WHERE user_id = $1 AND card_id = $2;

-- name: ListReviewStatesByCards :many
SELECT user_id, card_id, ease, interval_days, repetitions, lapses, due_at, reviewed_at
FROM review_states
WHERE user_id = $1 AND card_id = ANY(sqlc.arg(card_ids)::uuid[]);

-- name: UpsertReviewState :exec
INSERT INTO review_states (user_id, card_id, ease, interval_days, repetitions, lapses, due_at, reviewed_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (user_id, card_id) DO UPDATE
SET ease = EXCLUDED.ease,
    interval_days = EXCLUDED.interval_days,
    repetitions = EXCLUDED.repetitions,
    lapses = EXCLUDED.lapses,
    due_at = EXCLUDED.due_at,
    reviewed_at = EXCLUDED.reviewed_at;

-- name: DeleteReviewStatesByCards :exec
DELETE FROM review_states
WHERE user_id = $1 AND card_id = ANY(sqlc.arg(card_ids)::uuid[]);

-- name: InsertReviewLog :exec
INSERT INTO review_log (id, user_id, card_id, grade, was_new, previous_interval_days, interval_days, ease, reviewed_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: DeleteReviewLogByCards :exec
DELETE FROM review_log
WHERE user_id = $1 AND card_id = ANY(sqlc.arg(card_ids)::uuid[]);
