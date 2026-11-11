-- name: InsertDeck :exec
INSERT INTO decks (id, user_id, name, description, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: GetDeck :one
SELECT id, user_id, name, description, created_at, updated_at
FROM decks
WHERE id = $1 AND user_id = $2;

-- name: ListDecks :many
SELECT id, user_id, name, description, created_at, updated_at
FROM decks
WHERE user_id = $1
ORDER BY created_at, id;

-- name: UpdateDeck :execrows
UPDATE decks
SET name = $3, description = $4, updated_at = $5
WHERE id = $1 AND user_id = $2;

-- name: DeleteDeck :execrows
DELETE FROM decks
WHERE id = $1 AND user_id = $2;

-- name: DeckExists :one
SELECT EXISTS (SELECT 1 FROM decks WHERE id = $1 AND user_id = $2);
