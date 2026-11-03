-- name: InsertCard :exec
INSERT INTO cards (id, user_id, title, content, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: GetCard :one
SELECT id, user_id, title, content, created_at, updated_at
FROM cards
WHERE id = $1 AND user_id = $2;

-- name: ListCards :many
SELECT id, user_id, title, content, created_at, updated_at
FROM cards
WHERE user_id = $1
ORDER BY created_at, id;

-- name: UpdateCard :execrows
UPDATE cards
SET title = $3, content = $4, updated_at = $5
WHERE id = $1 AND user_id = $2;

-- name: DeleteCard :execrows
DELETE FROM cards
WHERE id = $1 AND user_id = $2;
