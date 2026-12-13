CREATE TABLE cards (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id uuid NOT NULL,
    title text NOT NULL CHECK (title <> '' AND char_length(title) <= 5000),
    content text NOT NULL CHECK (content <> '' AND char_length(content) <= 5000),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL
);

CREATE INDEX cards_user_id_created_at_id_idx ON cards (user_id, created_at, id);
