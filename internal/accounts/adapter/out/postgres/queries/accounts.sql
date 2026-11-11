-- name: FindUserByIdentity :one
SELECT u.id, u.display_name, u.avatar_url, u.created_at, u.updated_at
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
SELECT id, display_name, avatar_url, created_at, updated_at
FROM users
WHERE id = $1;

-- name: ListUsers :many
SELECT id, display_name, avatar_url, created_at, updated_at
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
