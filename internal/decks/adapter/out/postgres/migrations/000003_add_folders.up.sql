CREATE TABLE folders (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL,
    parent_id uuid REFERENCES folders (id),
    name text NOT NULL CHECK (name <> '' AND char_length(name) <= 100),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    CHECK (parent_id IS NULL OR parent_id <> id)
);

CREATE INDEX folders_user_parent_idx ON folders (user_id, parent_id);

ALTER TABLE decks ADD COLUMN folder_id uuid REFERENCES folders (id);
CREATE INDEX decks_folder_idx ON decks (folder_id) WHERE folder_id IS NOT NULL;
