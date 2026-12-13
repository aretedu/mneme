CREATE TABLE characters (
    id uuid PRIMARY KEY,
    owner_id uuid NOT NULL,
    name text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 60),
    voice_id text NOT NULL CHECK (voice_id <> ''),
    speed double precision NOT NULL CHECK (speed BETWEEN 0.5 AND 2),
    pitch double precision NOT NULL CHECK (pitch BETWEEN -6 AND 6),
    pause double precision NOT NULL CHECK (pause BETWEEN 0 AND 3),
    expressiveness double precision NOT NULL CHECK (expressiveness BETWEEN 0 AND 1),
    sample_file_id uuid,
    consent_at timestamptz,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    CHECK (sample_file_id IS NULL OR consent_at IS NOT NULL)
);

CREATE INDEX characters_owner_idx ON characters (owner_id, created_at);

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
