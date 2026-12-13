-- name: InsertLoginAttempt :exec
INSERT INTO login_attempts (state, nonce, verifier, return_to, expires_at)
VALUES ($1, $2, $3, $4, $5);

-- name: TakeLoginAttempt :one
DELETE FROM login_attempts
WHERE state = $1
RETURNING state, nonce, verifier, return_to, expires_at;

-- name: DeleteExpiredLoginAttempts :exec
DELETE FROM login_attempts
WHERE expires_at <= $1;

-- name: DeleteExpiredSessions :exec
DELETE FROM sessions
WHERE expires_at <= $1;

-- name: InsertSession :exec
INSERT INTO sessions (token_hash, user_id, created_at, expires_at, last_seen_at)
VALUES ($1, $2, $3, $4, $5);

-- name: GetSession :one
SELECT token_hash, user_id, created_at, expires_at, last_seen_at
FROM sessions
WHERE token_hash = $1;

-- name: TouchSession :execrows
UPDATE sessions
SET last_seen_at = $2, expires_at = $3
WHERE token_hash = $1;

-- name: DeleteSession :execrows
DELETE FROM sessions
WHERE token_hash = $1;

-- name: DeleteUserSessions :execrows
DELETE FROM sessions
WHERE user_id = $1;

-- name: ListUserSessions :many
SELECT token_hash, user_id, created_at, expires_at, last_seen_at
FROM sessions
WHERE user_id = $1 AND expires_at > now()
ORDER BY last_seen_at DESC;

-- name: DeleteUserSession :execrows
DELETE FROM sessions
WHERE user_id = sqlc.arg(user_id) AND substring(token_hash FROM 1 FOR 8) = sqlc.arg(id_prefix)::bytea;
