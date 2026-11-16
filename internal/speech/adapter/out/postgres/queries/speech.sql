-- name: ListCharacters :many
SELECT id, owner_id, name, voice_id, speed, pitch, pause, expressiveness, sample_file_id, consent_at, created_at, updated_at
FROM characters
WHERE owner_id = $1
ORDER BY created_at, id;

-- name: GetCharacter :one
SELECT id, owner_id, name, voice_id, speed, pitch, pause, expressiveness, sample_file_id, consent_at, created_at, updated_at
FROM characters
WHERE owner_id = $1 AND id = $2;

-- name: CountCharacters :one
SELECT count(*) FROM characters WHERE owner_id = $1;

-- name: InsertCharacter :exec
INSERT INTO characters (id, owner_id, name, voice_id, speed, pitch, pause, expressiveness, sample_file_id, consent_at, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12);

-- name: UpdateCharacter :execrows
UPDATE characters
SET name = $3, voice_id = $4, speed = $5, pitch = $6, pause = $7, expressiveness = $8, updated_at = $9
WHERE owner_id = $1 AND id = $2;

-- name: DeleteCharacter :execrows
DELETE FROM characters WHERE owner_id = $1 AND id = $2;

-- name: FindClip :one
SELECT id, owner_id, hash, file_id, subject, voice_id, text, duration_ms, size_bytes, created_at
FROM clips
WHERE owner_id = $1 AND hash = $2;

-- name: InsertClip :execrows
INSERT INTO clips (id, owner_id, hash, file_id, subject, voice_id, text, duration_ms, size_bytes, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
ON CONFLICT (owner_id, hash) DO NOTHING;

-- name: DeleteSubjectClips :many
DELETE FROM clips
WHERE owner_id = $1 AND subject = $2 AND id <> $3
RETURNING id, owner_id, hash, file_id, subject, voice_id, text, duration_ms, size_bytes, created_at;

-- name: DeleteClipsByFiles :execrows
DELETE FROM clips
WHERE owner_id = $1 AND file_id = ANY(sqlc.arg(file_ids)::uuid[]);

-- name: DeleteOwnerClips :execrows
DELETE FROM clips WHERE owner_id = $1;

-- name: DeleteOwnerCharacters :execrows
DELETE FROM characters WHERE owner_id = $1;
