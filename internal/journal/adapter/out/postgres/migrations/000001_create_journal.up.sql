CREATE TABLE admin_actions (
    id             uuid        PRIMARY KEY,
    admin_id       uuid        NOT NULL,
    target_user_id uuid        NOT NULL,
    target_name    text        NOT NULL,
    action         text        NOT NULL,
    reason         text        NOT NULL,
    payload        jsonb       NOT NULL DEFAULT '{}',
    outcome        text        NOT NULL CHECK (outcome IN ('pending', 'ok', 'failed')),
    error          text        NOT NULL DEFAULT '',
    at             timestamptz NOT NULL,
    finished_at    timestamptz
);

CREATE INDEX admin_actions_target_idx ON admin_actions (target_user_id, at DESC, id DESC);
CREATE INDEX admin_actions_admin_idx ON admin_actions (admin_id, at DESC);

CREATE TABLE admin_views (
    id             uuid        PRIMARY KEY,
    admin_id       uuid        NOT NULL,
    target_user_id uuid        NOT NULL,
    section        text        NOT NULL,
    at             timestamptz NOT NULL
);

CREATE INDEX admin_views_target_idx ON admin_views (target_user_id, at DESC, id DESC);
CREATE INDEX admin_views_at_idx ON admin_views (at);
