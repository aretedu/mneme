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

CREATE TABLE poems (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL,
    folder_id uuid REFERENCES folders (id),
    title text NOT NULL CHECK (title <> '' AND char_length(title) <= 200),
    author text NOT NULL CHECK (char_length(author) <= 200),
    authorship text NOT NULL CHECK (authorship IN ('own', 'other')),
    language text NOT NULL CHECK (language IN ('uk', 'en')),
    source text NOT NULL CHECK (char_length(source) <= 500),
    body text NOT NULL CHECK (body <> ''),
    voice text NOT NULL,
    first_line text NOT NULL,
    stanzas integer NOT NULL CHECK (stanzas > 0),
    lines integer NOT NULL CHECK (lines > 0),
    version integer NOT NULL CHECK (version > 0),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL
);

CREATE INDEX poems_user_idx ON poems (user_id, created_at, id);
CREATE INDEX poems_folder_idx ON poems (folder_id) WHERE folder_id IS NOT NULL;
