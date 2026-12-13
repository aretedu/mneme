-- name: GetReviewState :one
SELECT user_id, card_id, ease, interval_days, repetitions, lapses, due_at, reviewed_at, stability, difficulty, streak, reviews, retired_at
FROM review_states
WHERE user_id = $1 AND card_id = $2;

-- name: ListReviewStatesByCards :many
SELECT user_id, card_id, ease, interval_days, repetitions, lapses, due_at, reviewed_at, stability, difficulty, streak, reviews, retired_at
FROM review_states
WHERE user_id = $1 AND card_id = ANY(sqlc.arg(card_ids)::uuid[]);

-- name: UpsertReviewState :exec
INSERT INTO review_states (user_id, card_id, ease, interval_days, repetitions, lapses, due_at, reviewed_at, stability, difficulty, streak, reviews, retired_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
ON CONFLICT (user_id, card_id) DO UPDATE
SET ease = EXCLUDED.ease,
    interval_days = EXCLUDED.interval_days,
    repetitions = EXCLUDED.repetitions,
    lapses = EXCLUDED.lapses,
    due_at = EXCLUDED.due_at,
    reviewed_at = EXCLUDED.reviewed_at,
    stability = EXCLUDED.stability,
    difficulty = EXCLUDED.difficulty,
    streak = EXCLUDED.streak,
    reviews = EXCLUDED.reviews,
    retired_at = EXCLUDED.retired_at;

-- name: RestoreReviewState :execrows
UPDATE review_states
SET retired_at = NULL, streak = 0
WHERE user_id = $1 AND card_id = $2;

-- name: DeleteReviewStatesByCards :exec
DELETE FROM review_states
WHERE user_id = $1 AND card_id = ANY(sqlc.arg(card_ids)::uuid[]);

-- name: InsertReviewLog :exec
INSERT INTO review_log (id, user_id, card_id, grade, was_new, previous_interval_days, interval_days, ease, reviewed_at, algorithm, stability, difficulty)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12);

-- name: DeleteReviewLogByCards :exec
DELETE FROM review_log
WHERE user_id = $1 AND card_id = ANY(sqlc.arg(card_ids)::uuid[]);

-- name: CountIntroducedSince :one
SELECT count(*)
FROM review_log
WHERE user_id = $1
  AND was_new
  AND reviewed_at >= sqlc.arg(since)
  AND card_id = ANY(sqlc.arg(card_ids)::uuid[]);

-- name: DailyReviewStats :many
SELECT
    to_char(reviewed_at AT TIME ZONE sqlc.arg(time_zone)::text, 'YYYY-MM-DD')::text AS day,
    count(*) AS reviews,
    count(*) FILTER (WHERE grade = 1) AS again,
    count(*) FILTER (WHERE was_new) AS new_cards,
    count(*) FILTER (WHERE NOT was_new) AS mature_reviews,
    count(*) FILTER (WHERE NOT was_new AND grade = 1) AS mature_again
FROM review_log
WHERE user_id = $1
  AND reviewed_at >= sqlc.arg(since)
  AND (sqlc.narg(card_ids)::uuid[] IS NULL OR card_id = ANY(sqlc.narg(card_ids)::uuid[]))
GROUP BY 1
ORDER BY 1;

-- name: ListReviewLog :many
SELECT id, user_id, card_id, grade, was_new, previous_interval_days, interval_days, ease, reviewed_at, algorithm, stability, difficulty
FROM review_log
WHERE user_id = $1 AND reviewed_at < sqlc.arg(before)
ORDER BY reviewed_at DESC, id DESC
LIMIT sqlc.arg(row_limit);

-- name: ReviewTotals :one
SELECT count(*)::bigint AS total, COALESCE(max(reviewed_at), 'epoch'::timestamptz)::timestamptz AS last_reviewed_at
FROM review_log
WHERE user_id = $1;
