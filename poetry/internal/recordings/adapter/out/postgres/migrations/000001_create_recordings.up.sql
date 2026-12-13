CREATE TABLE recordings (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL,
    poem_id uuid NOT NULL,
    stanza_key text,
    file_id uuid NOT NULL UNIQUE,
    content_type text NOT NULL,
    size bigint NOT NULL CHECK (size > 0),
    duration_ms integer NOT NULL CHECK (duration_ms >= 0),
    created_at timestamptz NOT NULL
);

CREATE INDEX recordings_poem_idx ON recordings (user_id, poem_id, created_at);
