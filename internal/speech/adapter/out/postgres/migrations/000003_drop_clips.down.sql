CREATE TABLE clips (
    id uuid PRIMARY KEY,
    owner_id uuid NOT NULL,
    hash text NOT NULL CHECK (char_length(hash) = 64),
    file_id uuid NOT NULL UNIQUE,
    subject text NOT NULL DEFAULT '',
    voice_id text NOT NULL,
    text text NOT NULL,
    duration_ms bigint NOT NULL CHECK (duration_ms >= 0),
    size_bytes bigint NOT NULL CHECK (size_bytes > 0),
    created_at timestamptz NOT NULL,
    UNIQUE (owner_id, hash)
);

CREATE INDEX clips_subject_idx ON clips (owner_id, subject) WHERE subject <> '';
