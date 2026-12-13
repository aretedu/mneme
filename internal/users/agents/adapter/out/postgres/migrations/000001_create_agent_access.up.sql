CREATE TABLE oauth_clients (
    id text PRIMARY KEY,
    name text NOT NULL CHECK (name <> '' AND char_length(name) <= 100),
    redirect_uris text[] NOT NULL CHECK (cardinality(redirect_uris) BETWEEN 1 AND 10),
    created_at timestamptz NOT NULL
);

CREATE TABLE oauth_requests (
    id text PRIMARY KEY,
    client_id text NOT NULL REFERENCES oauth_clients (id) ON DELETE CASCADE,
    redirect_uri text NOT NULL,
    state text NOT NULL,
    code_challenge text NOT NULL,
    scope text NOT NULL CHECK (scope IN ('read', 'write')),
    created_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL
);

CREATE INDEX oauth_requests_expires_idx ON oauth_requests (expires_at);

CREATE TABLE oauth_codes (
    code_hash bytea PRIMARY KEY,
    client_id text NOT NULL REFERENCES oauth_clients (id) ON DELETE CASCADE,
    user_id uuid NOT NULL,
    redirect_uri text NOT NULL,
    code_challenge text NOT NULL,
    scope text NOT NULL CHECK (scope IN ('read', 'write')),
    expires_at timestamptz NOT NULL
);

CREATE INDEX oauth_codes_expires_idx ON oauth_codes (expires_at);
CREATE INDEX oauth_codes_user_idx ON oauth_codes (user_id);

CREATE TABLE agent_tokens (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL,
    kind text NOT NULL CHECK (kind IN ('personal', 'oauth')),
    name text NOT NULL,
    client_id text REFERENCES oauth_clients (id) ON DELETE CASCADE,
    scope text NOT NULL CHECK (scope IN ('read', 'write')),
    prefix text NOT NULL,
    access_hash bytea NOT NULL UNIQUE,
    access_expires_at timestamptz,
    refresh_hash bytea UNIQUE,
    refresh_expires_at timestamptz,
    created_at timestamptz NOT NULL,
    last_used_at timestamptz,
    CHECK ((kind = 'oauth') = (client_id IS NOT NULL))
);

CREATE INDEX agent_tokens_user_idx ON agent_tokens (user_id, created_at);
CREATE INDEX agent_tokens_refresh_expires_idx ON agent_tokens (refresh_expires_at) WHERE refresh_expires_at IS NOT NULL;
