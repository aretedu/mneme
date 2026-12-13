ALTER TABLE cards ADD COLUMN deck_id uuid NOT NULL;

CREATE INDEX cards_user_id_deck_id_created_at_id_idx ON cards (user_id, deck_id, created_at, id);
