-- name: InsertDeck :exec
INSERT INTO decks (id, user_id, name, description, created_at, updated_at, visibility, share_token, published_at, origin_deck_id, origin_author_id, copies)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12);

-- name: GetDeck :one
SELECT id, user_id, name, description, created_at, updated_at, visibility, share_token, published_at, origin_deck_id, origin_author_id, copies
FROM decks
WHERE id = $1 AND user_id = $2;

-- name: ListDecks :many
SELECT id, user_id, name, description, created_at, updated_at, visibility, share_token, published_at, origin_deck_id, origin_author_id, copies
FROM decks
WHERE user_id = $1
ORDER BY created_at, id;

-- name: UpdateDeck :execrows
UPDATE decks
SET name = $3, description = $4, updated_at = $5, visibility = $6, share_token = $7, published_at = $8
WHERE id = $1 AND user_id = $2;

-- name: DeleteDeck :execrows
DELETE FROM decks
WHERE id = $1 AND user_id = $2;

-- name: DeckExists :one
SELECT EXISTS (SELECT 1 FROM decks WHERE id = $1 AND user_id = $2);

-- name: GetPublicDeck :one
SELECT id, user_id, name, description, created_at, updated_at, visibility, share_token, published_at, origin_deck_id, origin_author_id, copies
FROM decks
WHERE id = $1 AND visibility = 'public';

-- name: GetSharedDeck :one
SELECT id, user_id, name, description, created_at, updated_at, visibility, share_token, published_at, origin_deck_id, origin_author_id, copies
FROM decks
WHERE share_token = $1 AND visibility = 'shared';

-- name: ListPublicDecks :many
SELECT id, user_id, name, description, created_at, updated_at, visibility, share_token, published_at, origin_deck_id, origin_author_id, copies
FROM decks
WHERE visibility = 'public'
  AND (sqlc.arg(query)::text = '' OR name ILIKE '%' || sqlc.arg(query)::text || '%' ESCAPE '\' OR description ILIKE '%' || sqlc.arg(query)::text || '%' ESCAPE '\')
ORDER BY published_at DESC, id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: IncrementDeckCopies :exec
UPDATE decks
SET copies = copies + 1
WHERE id = $1;
