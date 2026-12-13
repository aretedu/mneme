CREATE TABLE users (
    id uuid PRIMARY KEY,
    display_name text NOT NULL CHECK (display_name <> '' AND char_length(display_name) <= 100),
    avatar_url text NOT NULL DEFAULT '' CHECK (char_length(avatar_url) <= 2048),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL
);

CREATE TABLE identities (
    provider text NOT NULL CHECK (provider <> ''),
    subject text NOT NULL CHECK (subject <> ''),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    email text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL,
    last_sign_in_at timestamptz NOT NULL,
    PRIMARY KEY (provider, subject)
);

CREATE INDEX identities_user_id_idx ON identities (user_id);
