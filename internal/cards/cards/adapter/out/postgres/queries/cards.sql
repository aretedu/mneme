-- name: InsertCard :exec
INSERT INTO cards (id, user_id, deck_id, title, content, created_at, updated_at, front, back)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: GetCard :one
SELECT id, user_id, title, content, created_at, updated_at, deck_id, front, back
FROM cards
WHERE id = $1 AND user_id = $2;

-- name: ListCards :many
SELECT id, user_id, title, content, created_at, updated_at, deck_id, front, back
FROM cards
WHERE user_id = $1
ORDER BY created_at, id;

-- name: ListCardsByDeck :many
SELECT id, user_id, title, content, created_at, updated_at, deck_id, front, back
FROM cards
WHERE user_id = $1 AND deck_id = $2
ORDER BY created_at, id;

-- name: ListCardIDsByDeck :many
SELECT id
FROM cards
WHERE user_id = $1 AND deck_id = $2;

-- name: UpdateCard :execrows
UPDATE cards
SET deck_id = $3, title = $4, content = $5, updated_at = $6, front = $7, back = $8
WHERE id = $1 AND user_id = $2;

-- name: DeleteCard :execrows
DELETE FROM cards
WHERE id = $1 AND user_id = $2;

-- name: DeleteCardsByDeck :exec
DELETE FROM cards
WHERE user_id = $1 AND deck_id = $2;

-- name: GetCardInDeck :one
SELECT id, user_id, title, content, created_at, updated_at, deck_id, front, back
FROM cards
WHERE id = $1 AND deck_id = $2;

-- name: ListDeckCards :many
SELECT id, user_id, title, content, created_at, updated_at, deck_id, front, back
FROM cards
WHERE deck_id = $1
ORDER BY created_at, id;

-- name: CountDeckCards :many
SELECT deck_id, count(*) AS cards
FROM cards
WHERE deck_id = ANY(sqlc.arg(deck_ids)::uuid[])
GROUP BY deck_id;

-- name: ListCardImages :many
SELECT id, card_id, user_id, content_type, width, height, size_bytes, created_at, file_id
FROM card_images
WHERE card_id = ANY(sqlc.arg(card_ids)::uuid[]);

-- name: DeleteCardImage :one
DELETE FROM card_images
WHERE card_id = $1 AND user_id = $2
RETURNING id, card_id, user_id, content_type, width, height, size_bytes, created_at, file_id;

-- name: InsertCardImage :exec
INSERT INTO card_images (id, card_id, user_id, content_type, width, height, size_bytes, created_at, file_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: ListImageFilesByDeck :many
SELECT i.file_id
FROM card_images i
JOIN cards c ON c.id = i.card_id
WHERE c.user_id = $1 AND c.deck_id = $2;

-- name: DeleteImagesByFiles :many
DELETE FROM card_images
WHERE user_id = $1 AND file_id = ANY(sqlc.arg(file_ids)::uuid[])
RETURNING file_id;

-- name: MoveCardsToDeck :execrows
UPDATE cards
SET deck_id = sqlc.arg(to_deck_id), updated_at = sqlc.arg(updated_at)
WHERE user_id = $1 AND deck_id = sqlc.arg(from_deck_id) AND id = ANY(sqlc.arg(card_ids)::uuid[]);
