CREATE TABLE decks (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id uuid NOT NULL,
    name text NOT NULL CHECK (name <> '' AND char_length(name) <= 200),
    description text NOT NULL DEFAULT '' CHECK (char_length(description) <= 5000),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL
);

CREATE INDEX decks_user_id_created_at_id_idx ON decks (user_id, created_at, id);
