CREATE TABLE visitors (
    id            uuid        PRIMARY KEY,
    user_id       uuid,
    first_seen_at timestamptz NOT NULL,
    last_seen_at  timestamptz NOT NULL,
    ip            text        NOT NULL DEFAULT '',
    country       text        NOT NULL DEFAULT '',
    user_agent    text        NOT NULL DEFAULT '' CHECK (char_length(user_agent) <= 512),
    bot           boolean     NOT NULL DEFAULT false,
    views         integer     NOT NULL DEFAULT 0
);

CREATE INDEX visitors_last_seen_idx ON visitors (last_seen_at DESC, id DESC);
CREATE INDEX visitors_user_idx ON visitors (user_id) WHERE user_id IS NOT NULL;
CREATE INDEX visitors_ip_idx ON visitors (ip);

CREATE TABLE page_views (
    id         uuid        PRIMARY KEY,
    visitor_id uuid        NOT NULL REFERENCES visitors (id) ON DELETE CASCADE,
    user_id    uuid,
    at         timestamptz NOT NULL,
    path       text        NOT NULL CHECK (char_length(path) <= 512),
    referrer   text        NOT NULL DEFAULT '' CHECK (char_length(referrer) <= 512),
    ip         text        NOT NULL DEFAULT '',
    country    text        NOT NULL DEFAULT '',
    user_agent text        NOT NULL DEFAULT '' CHECK (char_length(user_agent) <= 512),
    bot        boolean     NOT NULL DEFAULT false
);

CREATE INDEX page_views_visitor_idx ON page_views (visitor_id, at DESC, id DESC);
CREATE INDEX page_views_at_idx ON page_views (at);
