ALTER TABLE decks
    ADD COLUMN visibility text NOT NULL DEFAULT 'private' CHECK (visibility IN ('private', 'shared', 'public')),
    ADD COLUMN share_token text UNIQUE CHECK (share_token IS NULL OR char_length(share_token) >= 20),
    ADD COLUMN published_at timestamptz,
    ADD COLUMN origin_deck_id uuid,
    ADD COLUMN origin_author_id uuid,
    ADD COLUMN copies integer NOT NULL DEFAULT 0 CHECK (copies >= 0),
    ADD CONSTRAINT decks_share_token_only_when_shared CHECK ((visibility = 'shared') = (share_token IS NOT NULL)),
    ADD CONSTRAINT decks_published_only_when_public CHECK ((visibility = 'public') = (published_at IS NOT NULL)),
    ADD CONSTRAINT decks_origin_complete CHECK ((origin_deck_id IS NULL) = (origin_author_id IS NULL));

CREATE INDEX decks_public_published_idx ON decks (published_at DESC, id) WHERE visibility = 'public';
