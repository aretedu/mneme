-- name: InsertClient :exec
INSERT INTO oauth_clients (id, name, redirect_uris, created_at)
VALUES ($1, $2, $3, $4);

-- name: GetClient :one
SELECT id, name, redirect_uris, created_at
FROM oauth_clients
WHERE id = $1;

-- name: DeleteStaleClients :exec
DELETE FROM oauth_clients c
WHERE c.created_at < $1
  AND NOT EXISTS (SELECT 1 FROM agent_tokens t WHERE t.client_id = c.id)
  AND NOT EXISTS (SELECT 1 FROM oauth_codes o WHERE o.client_id = c.id)
  AND NOT EXISTS (SELECT 1 FROM oauth_requests r WHERE r.client_id = c.id);

-- name: InsertRequest :exec
INSERT INTO oauth_requests (id, client_id, redirect_uri, state, code_challenge, scope, created_at, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: GetRequest :one
SELECT id, client_id, redirect_uri, state, code_challenge, scope, created_at, expires_at
FROM oauth_requests
WHERE id = $1 AND expires_at > $2;

-- name: TakeRequest :one
DELETE FROM oauth_requests
WHERE id = $1 AND expires_at > $2
RETURNING id, client_id, redirect_uri, state, code_challenge, scope, created_at, expires_at;

-- name: InsertCode :exec
INSERT INTO oauth_codes (code_hash, client_id, user_id, redirect_uri, code_challenge, scope, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: TakeCode :one
DELETE FROM oauth_codes
WHERE code_hash = $1
RETURNING code_hash, client_id, user_id, redirect_uri, code_challenge, scope, expires_at;

-- name: InsertToken :exec
INSERT INTO agent_tokens (id, user_id, kind, name, client_id, scope, prefix, access_hash, access_expires_at, refresh_hash, refresh_expires_at, created_at, last_used_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13);

-- name: FindTokenByAccess :one
SELECT id, user_id, kind, name, client_id, scope, prefix, access_hash, access_expires_at, refresh_hash, refresh_expires_at, created_at, last_used_at
FROM agent_tokens
WHERE access_hash = $1;

-- name: FindTokenByRefresh :one
SELECT id, user_id, kind, name, client_id, scope, prefix, access_hash, access_expires_at, refresh_hash, refresh_expires_at, created_at, last_used_at
FROM agent_tokens
WHERE refresh_hash = $1;

-- name: RotateToken :execrows
UPDATE agent_tokens
SET prefix = sqlc.arg(prefix),
    access_hash = sqlc.arg(access_hash),
    access_expires_at = sqlc.narg(access_expires_at),
    refresh_hash = sqlc.narg(refresh_hash),
    refresh_expires_at = sqlc.narg(refresh_expires_at)
WHERE id = sqlc.arg(id) AND refresh_hash = sqlc.arg(old_refresh);

-- name: TouchToken :exec
UPDATE agent_tokens
SET last_used_at = $2
WHERE id = $1;

-- name: ListTokens :many
SELECT id, user_id, kind, name, client_id, scope, prefix, access_hash, access_expires_at, refresh_hash, refresh_expires_at, created_at, last_used_at
FROM agent_tokens
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: CountPersonalTokens :one
SELECT count(*)::int
FROM agent_tokens
WHERE user_id = $1 AND kind = 'personal';

-- name: DeleteToken :execrows
DELETE FROM agent_tokens
WHERE id = $1 AND user_id = $2;

-- name: RevokeToken :exec
DELETE FROM agent_tokens
WHERE access_hash = $1 OR refresh_hash = $1;

-- name: DeleteExpiredRequests :exec
DELETE FROM oauth_requests
WHERE expires_at <= $1;

-- name: DeleteExpiredCodes :exec
DELETE FROM oauth_codes
WHERE expires_at <= $1;

-- name: DeleteExpiredTokens :exec
DELETE FROM agent_tokens
WHERE kind = 'oauth' AND refresh_expires_at <= $1;

-- name: DeleteUserTokens :exec
DELETE FROM agent_tokens
WHERE user_id = $1;

-- name: DeleteUserCodes :exec
DELETE FROM oauth_codes
WHERE user_id = $1;
