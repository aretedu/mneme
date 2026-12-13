DROP INDEX IF EXISTS cards_user_id_deck_id_created_at_id_idx;

ALTER TABLE cards DROP COLUMN IF EXISTS deck_id;
