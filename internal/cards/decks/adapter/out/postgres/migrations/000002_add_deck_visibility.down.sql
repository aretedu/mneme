DROP INDEX IF EXISTS decks_public_published_idx;

ALTER TABLE decks
    DROP CONSTRAINT IF EXISTS decks_origin_complete,
    DROP CONSTRAINT IF EXISTS decks_published_only_when_public,
    DROP CONSTRAINT IF EXISTS decks_share_token_only_when_shared,
    DROP COLUMN IF EXISTS copies,
    DROP COLUMN IF EXISTS origin_author_id,
    DROP COLUMN IF EXISTS origin_deck_id,
    DROP COLUMN IF EXISTS published_at,
    DROP COLUMN IF EXISTS share_token,
    DROP COLUMN IF EXISTS visibility;
