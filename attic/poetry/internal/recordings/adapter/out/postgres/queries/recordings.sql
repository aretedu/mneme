-- name: InsertRecording :exec
INSERT INTO recordings (id, user_id, poem_id, stanza_key, file_id, content_type, size, duration_ms, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: GetRecording :one
SELECT id, user_id, poem_id, stanza_key, file_id, content_type, size, duration_ms, created_at
FROM recordings
WHERE id = $1 AND user_id = $2;

-- name: ListRecordings :many
SELECT id, user_id, poem_id, stanza_key, file_id, content_type, size, duration_ms, created_at
FROM recordings
WHERE user_id = $1 AND poem_id = $2
ORDER BY created_at DESC, id;

-- name: CountRecordings :one
SELECT count(*) FROM recordings WHERE user_id = $1 AND poem_id = $2;

-- name: DeleteRecording :execrows
DELETE FROM recordings WHERE id = $1 AND user_id = $2;

-- name: DeletePoemRecordings :many
DELETE FROM recordings WHERE user_id = $1 AND poem_id = $2 RETURNING file_id;

-- name: DeleteRecordingsByFiles :execrows
DELETE FROM recordings WHERE user_id = $1 AND file_id = ANY(sqlc.arg(file_ids)::uuid[]);

-- name: DeleteUserRecordings :execrows
DELETE FROM recordings WHERE user_id = $1;
