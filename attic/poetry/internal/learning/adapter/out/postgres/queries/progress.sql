-- name: ListPoemProgress :many
SELECT user_id, poem_id, stanza_key, stage, ease, interval_days, repetitions, lapses, due_at, reviewed_at, updated_at
FROM stanza_progress
WHERE user_id = $1 AND poem_id = $2;

-- name: ListUserProgress :many
SELECT user_id, poem_id, stanza_key, stage, ease, interval_days, repetitions, lapses, due_at, reviewed_at, updated_at
FROM stanza_progress
WHERE user_id = $1;

-- name: UpsertProgress :exec
INSERT INTO stanza_progress (user_id, poem_id, stanza_key, stage, ease, interval_days, repetitions, lapses, due_at, reviewed_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
ON CONFLICT (user_id, poem_id, stanza_key) DO UPDATE
SET stage = EXCLUDED.stage, ease = EXCLUDED.ease, interval_days = EXCLUDED.interval_days, repetitions = EXCLUDED.repetitions,
    lapses = EXCLUDED.lapses, due_at = EXCLUDED.due_at, reviewed_at = EXCLUDED.reviewed_at, updated_at = EXCLUDED.updated_at;

-- name: InsertLog :exec
INSERT INTO learning_log (id, user_id, poem_id, stanza_key, stage, grade, answered_at)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: CountAnswersSince :one
SELECT count(*) FROM learning_log WHERE user_id = $1 AND answered_at >= $2;

-- name: DeleteStaleProgress :execrows
DELETE FROM stanza_progress
WHERE user_id = $1 AND poem_id = $2 AND NOT (stanza_key = ANY(sqlc.arg(keep)::text[]));

-- name: DeletePoemProgress :execrows
DELETE FROM stanza_progress WHERE user_id = $1 AND poem_id = $2;

-- name: DeletePoemLog :exec
DELETE FROM learning_log WHERE user_id = $1 AND poem_id = $2;

-- name: DeleteUserProgress :execrows
DELETE FROM stanza_progress WHERE user_id = $1;

-- name: DeleteUserLog :exec
DELETE FROM learning_log WHERE user_id = $1;

-- name: LockProgress :one
SELECT user_id, poem_id, stanza_key, stage, ease, interval_days, repetitions, lapses, due_at, reviewed_at, updated_at
FROM stanza_progress
WHERE user_id = $1 AND poem_id = $2 AND stanza_key = $3
FOR UPDATE;

-- name: LockPoem :exec
SELECT pg_advisory_xact_lock(hashtextextended(sqlc.arg(poem_id)::uuid::text, 0));
