-- name: GetReviewSession :one
SELECT user_id, deck_id, kind, cards, repeats, reviewed, steps, version, started_at, updated_at
FROM review_sessions
WHERE user_id = $1 AND deck_id = $2;

-- name: InsertReviewSession :exec
INSERT INTO review_sessions (user_id, deck_id, kind, cards, repeats, reviewed, steps, version, started_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: UpdateReviewSession :execrows
UPDATE review_sessions
SET cards = $3,
    repeats = $4,
    reviewed = $5,
    steps = $6,
    version = version + 1,
    updated_at = $7
WHERE user_id = $1 AND deck_id = $2 AND version = sqlc.arg(expected_version);

-- name: DeleteReviewSession :exec
DELETE FROM review_sessions
WHERE user_id = $1 AND deck_id = $2;

-- name: InsertReviewSessionStep :exec
INSERT INTO review_session_steps (user_id, deck_id, seq, card_id, log_id, before, after_reviewed_at, requeued, repeats, reviewed)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: ListReviewSessionSteps :many
SELECT user_id, deck_id, seq, card_id, log_id, before, after_reviewed_at, requeued, repeats, reviewed
FROM review_session_steps
WHERE user_id = $1 AND deck_id = $2
ORDER BY seq DESC
LIMIT sqlc.arg(row_limit);

-- name: DeleteReviewSessionStep :exec
DELETE FROM review_session_steps
WHERE user_id = $1 AND deck_id = $2 AND seq = $3;

-- name: DeleteReviewSessionSteps :exec
DELETE FROM review_session_steps
WHERE user_id = $1 AND deck_id = $2;

-- name: DeleteReviewLogEntry :exec
DELETE FROM review_log
WHERE user_id = $1 AND id = $2;

-- name: DeleteReviewState :exec
DELETE FROM review_states
WHERE user_id = $1 AND card_id = $2;
