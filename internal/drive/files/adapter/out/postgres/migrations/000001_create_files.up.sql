CREATE TABLE quotas (
    owner_id uuid PRIMARY KEY,
    used_bytes bigint NOT NULL DEFAULT 0 CHECK (used_bytes >= 0),
    file_count bigint NOT NULL DEFAULT 0 CHECK (file_count >= 0),
    quota_bytes bigint CHECK (quota_bytes IS NULL OR quota_bytes >= 0),
    updated_at timestamptz NOT NULL
);

CREATE TABLE files (
    id uuid PRIMARY KEY,
    owner_id uuid NOT NULL,
    service text NOT NULL CHECK (service ~ '^[a-z0-9-]{1,32}$'),
    name text NOT NULL CHECK (name <> '' AND char_length(name) <= 200),
    content_type text NOT NULL CHECK (content_type <> ''),
    size_bytes bigint NOT NULL CHECK (size_bytes > 0),
    object_key text NOT NULL UNIQUE CHECK (object_key <> ''),
    created_at timestamptz NOT NULL
);

CREATE INDEX files_owner_recent_idx ON files (owner_id, created_at DESC, id DESC);
CREATE INDEX files_owner_size_idx ON files (owner_id, size_bytes DESC, id DESC);
