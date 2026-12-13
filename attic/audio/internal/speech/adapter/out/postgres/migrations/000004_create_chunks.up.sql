CREATE TABLE chunks (
    owner_id uuid NOT NULL,
    key text NOT NULL CHECK (char_length(key) = 64),
    rate integer NOT NULL CHECK (rate BETWEEN 8000 AND 96000),
    samples integer NOT NULL CHECK (samples > 0),
    data bytea NOT NULL,
    size_bytes integer NOT NULL CHECK (size_bytes > 0),
    created_at timestamptz NOT NULL,
    used_at timestamptz NOT NULL,
    PRIMARY KEY (owner_id, key)
);

CREATE INDEX chunks_owner_used_idx ON chunks (owner_id, used_at);
CREATE INDEX chunks_used_idx ON chunks (used_at);
