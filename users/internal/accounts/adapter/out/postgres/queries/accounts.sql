-- name: FindUserByIdentity :one
SELECT u.id, u.display_name, u.avatar_url, u.created_at, u.updated_at, u.role, u.blocked_at, u.blocked_reason
FROM identities i
JOIN users u ON u.id = i.user_id
WHERE i.provider = $1 AND i.subject = $2;

-- name: InsertUser :exec
INSERT INTO users (id, display_name, avatar_url, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5);

-- name: InsertIdentity :exec
INSERT INTO identities (provider, subject, user_id, email, created_at, last_sign_in_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: TouchIdentity :execrows
UPDATE identities
SET email = $3, last_sign_in_at = $4
WHERE provider = $1 AND subject = $2;

-- name: GetUser :one
SELECT id, display_name, avatar_url, created_at, updated_at, role, blocked_at, blocked_reason
FROM users
WHERE id = $1;

-- name: ListUsers :many
SELECT id, display_name, avatar_url, created_at, updated_at, role, blocked_at, blocked_reason
FROM users
WHERE id = ANY(sqlc.arg(ids)::uuid[])
ORDER BY id;

-- name: UpdateUser :execrows
UPDATE users
SET display_name = $2, avatar_url = $3, updated_at = $4
WHERE id = $1;

-- name: DeleteUser :execrows
DELETE FROM users
WHERE id = $1;

-- name: SearchUsers :many
SELECT u.id, u.display_name, u.avatar_url, u.created_at, u.updated_at, u.role, u.blocked_at, u.blocked_reason
FROM users u
WHERE sqlc.arg(query)::text = ''
   OR u.id::text = lower(sqlc.arg(query)::text)
   OR u.display_name ILIKE '%' || sqlc.arg(query)::text || '%'
   OR EXISTS (SELECT 1 FROM identities i WHERE i.user_id = u.id AND i.email ILIKE '%' || sqlc.arg(query)::text || '%')
ORDER BY u.created_at DESC, u.id DESC
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: CountSearchUsers :one
SELECT count(*)
FROM users u
WHERE sqlc.arg(query)::text = ''
   OR u.id::text = lower(sqlc.arg(query)::text)
   OR u.display_name ILIKE '%' || sqlc.arg(query)::text || '%'
   OR EXISTS (SELECT 1 FROM identities i WHERE i.user_id = u.id AND i.email ILIKE '%' || sqlc.arg(query)::text || '%');

-- name: ListIdentities :many
SELECT provider, subject, user_id, email, created_at, last_sign_in_at
FROM identities
WHERE user_id = ANY(sqlc.arg(user_ids)::uuid[])
ORDER BY user_id, created_at;

-- name: FindUserIDsByEmail :many
SELECT DISTINCT user_id
FROM identities
WHERE lower(email) = lower(sqlc.arg(email)::text);

-- name: SetUserRole :execrows
UPDATE users
SET role = $2, updated_at = $3
WHERE id = $1;

-- name: SetUserBlocked :execrows
UPDATE users
SET blocked_at = $2, blocked_reason = $3, updated_at = $4
WHERE id = $1;
