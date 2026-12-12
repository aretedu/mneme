ALTER TABLE users
    ADD COLUMN role text NOT NULL DEFAULT 'user' CHECK (role IN ('user', 'admin')),
    ADD COLUMN blocked_at timestamptz,
    ADD COLUMN blocked_reason text NOT NULL DEFAULT '' CHECK (char_length(blocked_reason) <= 500);

CREATE INDEX identities_email_idx ON identities (lower(email));
CREATE INDEX users_created_at_idx ON users (created_at DESC, id DESC);
