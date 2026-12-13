-- name: InsertDeck :exec
INSERT INTO decks (id, user_id, name, description, created_at, updated_at, visibility, share_token, published_at, origin_deck_id, origin_author_id, copies, folder_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13);

-- name: GetDeck :one
SELECT id, user_id, name, description, created_at, updated_at, visibility, share_token, published_at, origin_deck_id, origin_author_id, copies, folder_id, ai_locked
FROM decks
WHERE id = $1 AND user_id = $2;

-- name: ListDecks :many
SELECT id, user_id, name, description, created_at, updated_at, visibility, share_token, published_at, origin_deck_id, origin_author_id, copies, folder_id, ai_locked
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
SELECT id, user_id, name, description, created_at, updated_at, visibility, share_token, published_at, origin_deck_id, origin_author_id, copies, folder_id, ai_locked
FROM decks
WHERE id = $1 AND visibility = 'public';

-- name: GetSharedDeck :one
SELECT id, user_id, name, description, created_at, updated_at, visibility, share_token, published_at, origin_deck_id, origin_author_id, copies, folder_id, ai_locked
FROM decks
WHERE share_token = $1 AND visibility = 'shared';

-- name: ListPublicDecks :many
SELECT id, user_id, name, description, created_at, updated_at, visibility, share_token, published_at, origin_deck_id, origin_author_id, copies, folder_id, ai_locked
FROM decks
WHERE visibility = 'public'
  AND (sqlc.arg(query)::text = '' OR name ILIKE '%' || sqlc.arg(query)::text || '%' ESCAPE '\' OR description ILIKE '%' || sqlc.arg(query)::text || '%' ESCAPE '\')
ORDER BY published_at DESC, id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: IncrementDeckCopies :exec
UPDATE decks
SET copies = copies + 1
WHERE id = $1;

-- name: MoveDeck :execrows
UPDATE decks
SET folder_id = $3, updated_at = $4
WHERE id = $1 AND user_id = $2;

-- name: SetDeckAILock :execrows
UPDATE decks
SET ai_locked = $3
WHERE id = $1 AND user_id = $2;

-- name: ListFolders :many
SELECT id, user_id, parent_id, name, created_at, updated_at
FROM folders
WHERE user_id = $1
ORDER BY name, id;

-- name: InsertFolder :exec
INSERT INTO folders (id, user_id, parent_id, name, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: UpdateFolder :execrows
UPDATE folders
SET parent_id = $3, name = $4, updated_at = $5
WHERE id = $1 AND user_id = $2;

-- name: FolderIsEmpty :one
SELECT (NOT EXISTS (SELECT 1 FROM folders f WHERE f.parent_id = sqlc.arg(id)::uuid AND f.user_id = sqlc.arg(user_id))
   AND NOT EXISTS (SELECT 1 FROM decks d WHERE d.folder_id = sqlc.arg(id)::uuid AND d.user_id = sqlc.arg(user_id)))::bool AS empty;

-- name: DeleteFolder :execrows
DELETE FROM folders
WHERE id = $1 AND user_id = $2;

-- name: DeleteUserFolders :execrows
DELETE FROM folders
WHERE user_id = $1;
