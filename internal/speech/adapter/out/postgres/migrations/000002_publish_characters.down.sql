DROP INDEX IF EXISTS characters_public_idx;
ALTER TABLE characters
    DROP COLUMN IF EXISTS public,
    DROP COLUMN IF EXISTS published_at,
    DROP COLUMN IF EXISTS copies,
    DROP COLUMN IF EXISTS origin_character_id,
    DROP COLUMN IF EXISTS origin_author_id;
