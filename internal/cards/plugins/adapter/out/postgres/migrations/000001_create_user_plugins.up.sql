CREATE TABLE user_plugins (
    user_id uuid NOT NULL,
    plugin_id text NOT NULL CHECK (plugin_id ~ '^[a-z][a-z0-9-]{1,31}$'),
    installed boolean NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (user_id, plugin_id)
);
