-- name: ListCharacters :many
SELECT id, owner_id, name, voice_id, speed, pitch, pause, expressiveness, sample_file_id, consent_at, created_at, updated_at, public, published_at, copies, origin_character_id, origin_author_id
FROM characters
WHERE owner_id = $1
ORDER BY created_at, id;

-- name: GetCharacter :one
SELECT id, owner_id, name, voice_id, speed, pitch, pause, expressiveness, sample_file_id, consent_at, created_at, updated_at, public, published_at, copies, origin_character_id, origin_author_id
FROM characters
WHERE owner_id = $1 AND id = $2;

-- name: CountCharacters :one
SELECT count(*) FROM characters WHERE owner_id = $1;

-- name: InsertCharacter :exec
INSERT INTO characters (id, owner_id, name, voice_id, speed, pitch, pause, expressiveness, sample_file_id, consent_at, created_at, updated_at, public, published_at, copies, origin_character_id, origin_author_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17);

-- name: UpdateCharacter :execrows
UPDATE characters
SET name = $3, voice_id = $4, speed = $5, pitch = $6, pause = $7, expressiveness = $8, updated_at = $9
WHERE owner_id = $1 AND id = $2;

-- name: DeleteCharacter :execrows
DELETE FROM characters WHERE owner_id = $1 AND id = $2;

-- name: DeleteOwnerCharacters :execrows
DELETE FROM characters WHERE owner_id = $1;

-- name: SetCharacterPublic :execrows
UPDATE characters
SET public = $3, published_at = $4, updated_at = $5
WHERE owner_id = $1 AND id = $2;

-- name: GetPublicCharacter :one
SELECT id, owner_id, name, voice_id, speed, pitch, pause, expressiveness, sample_file_id, consent_at, created_at, updated_at, public, published_at, copies, origin_character_id, origin_author_id
FROM characters
WHERE id = $1 AND public;

-- name: ListPublicCharacters :many
SELECT id, owner_id, name, voice_id, speed, pitch, pause, expressiveness, sample_file_id, consent_at, created_at, updated_at, public, published_at, copies, origin_character_id, origin_author_id
FROM characters
WHERE public
  AND (sqlc.arg(query)::text = '' OR name ILIKE '%' || sqlc.arg(query)::text || '%' ESCAPE '\')
ORDER BY published_at DESC, id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: IncrementCharacterCopies :exec
UPDATE characters SET copies = copies + 1 WHERE id = $1;

-- name: TouchChunk :one
UPDATE chunks SET used_at = $3
WHERE owner_id = $1 AND key = $2
RETURNING rate, samples, data;

-- name: UpsertChunk :exec
INSERT INTO chunks (owner_id, key, rate, samples, data, size_bytes, created_at, used_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $7)
ON CONFLICT (owner_id, key) DO UPDATE SET used_at = EXCLUDED.used_at;

-- name: EvictChunks :execrows
DELETE FROM chunks c
USING (
    SELECT ranked.key
    FROM (
        SELECT owned.key, sum(owned.size_bytes) OVER (ORDER BY owned.used_at DESC, owned.key) AS total
        FROM chunks owned
        WHERE owned.owner_id = $1
    ) ranked
    WHERE ranked.total > sqlc.arg(budget)::bigint
) old
WHERE c.owner_id = $1 AND c.key = old.key;

-- name: ExpireChunks :execrows
DELETE FROM chunks WHERE used_at < $1;

-- name: DeleteOwnerChunks :execrows
DELETE FROM chunks WHERE owner_id = $1;
