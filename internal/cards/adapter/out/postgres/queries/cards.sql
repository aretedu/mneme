-- name: InsertCard :exec
INSERT INTO cards (id, user_id, deck_id, title, content, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: GetCard :one
SELECT id, user_id, title, content, created_at, updated_at, deck_id
FROM cards
WHERE id = $1 AND user_id = $2;

-- name: ListCards :many
SELECT id, user_id, title, content, created_at, updated_at, deck_id
FROM cards
WHERE user_id = $1
ORDER BY created_at, id;

-- name: ListCardsByDeck :many
SELECT id, user_id, title, content, created_at, updated_at, deck_id
FROM cards
WHERE user_id = $1 AND deck_id = $2
ORDER BY created_at, id;

-- name: ListCardIDsByDeck :many
SELECT id
FROM cards
WHERE user_id = $1 AND deck_id = $2;

-- name: UpdateCard :execrows
UPDATE cards
SET deck_id = $3, title = $4, content = $5, updated_at = $6
WHERE id = $1 AND user_id = $2;

-- name: DeleteCard :execrows
DELETE FROM cards
WHERE id = $1 AND user_id = $2;

-- name: DeleteCardsByDeck :exec
DELETE FROM cards
WHERE user_id = $1 AND deck_id = $2;
