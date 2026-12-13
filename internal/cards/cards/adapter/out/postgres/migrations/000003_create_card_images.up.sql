CREATE TABLE card_images (
    id uuid PRIMARY KEY,
    card_id uuid NOT NULL REFERENCES cards (id) ON DELETE CASCADE,
    user_id uuid NOT NULL,
    object_key text NOT NULL UNIQUE CHECK (object_key <> ''),
    content_type text NOT NULL CHECK (content_type IN ('image/jpeg', 'image/png')),
    width integer NOT NULL CHECK (width > 0),
    height integer NOT NULL CHECK (height > 0),
    size_bytes bigint NOT NULL CHECK (size_bytes > 0),
    created_at timestamptz NOT NULL
);

CREATE UNIQUE INDEX card_images_card_id_idx ON card_images (card_id);
CREATE INDEX card_images_user_id_idx ON card_images (user_id);
