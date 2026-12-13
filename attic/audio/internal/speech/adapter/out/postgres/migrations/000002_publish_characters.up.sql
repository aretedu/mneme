ALTER TABLE characters
    ADD COLUMN public boolean NOT NULL DEFAULT false,
    ADD COLUMN published_at timestamptz,
    ADD COLUMN copies integer NOT NULL DEFAULT 0 CHECK (copies >= 0),
    ADD COLUMN origin_character_id uuid,
    ADD COLUMN origin_author_id uuid,
    ADD CONSTRAINT characters_published_when_public CHECK (public = (published_at IS NOT NULL)),
    ADD CONSTRAINT characters_origin_complete CHECK ((origin_character_id IS NULL) = (origin_author_id IS NULL));

CREATE INDEX characters_public_idx ON characters (published_at DESC, id) WHERE public;
