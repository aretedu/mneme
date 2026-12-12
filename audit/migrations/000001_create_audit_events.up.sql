CREATE TABLE audit_events (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL,
    at timestamptz NOT NULL,
    kind text NOT NULL CHECK (kind <> '' AND char_length(kind) <= 64),
    actor_type text NOT NULL CHECK (actor_type IN ('user', 'agent', 'admin', 'system')),
    actor_id text NOT NULL DEFAULT '' CHECK (char_length(actor_id) <= 64),
    subject_type text NOT NULL DEFAULT '' CHECK (char_length(subject_type) <= 32),
    subject_id text NOT NULL DEFAULT '' CHECK (char_length(subject_id) <= 64),
    data jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (octet_length(data::text) <= 4096)
);

CREATE INDEX audit_events_user_at_idx ON audit_events (user_id, at DESC, id DESC);
CREATE INDEX audit_events_at_idx ON audit_events (at);
