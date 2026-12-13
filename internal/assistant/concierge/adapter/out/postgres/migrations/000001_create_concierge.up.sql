CREATE TABLE concierge_conversations (
    id           uuid PRIMARY KEY,
    user_id      uuid NOT NULL,
    awaiting     text NOT NULL DEFAULT '' CHECK (awaiting IN ('', 'clarify')),
    pending_text text NOT NULL DEFAULT '',
    created_at   timestamptz NOT NULL,
    updated_at   timestamptz NOT NULL
);

CREATE INDEX concierge_conversations_user_idx ON concierge_conversations (user_id, updated_at DESC);
CREATE INDEX concierge_conversations_updated_idx ON concierge_conversations (updated_at);

CREATE TABLE concierge_messages (
    id              uuid PRIMARY KEY,
    conversation_id uuid NOT NULL REFERENCES concierge_conversations (id) ON DELETE CASCADE,
    user_id         uuid NOT NULL,
    role            text NOT NULL CHECK (role IN ('user', 'assistant')),
    text            text NOT NULL,
    created_at      timestamptz NOT NULL
);

CREATE INDEX concierge_messages_conversation_idx ON concierge_messages (conversation_id, created_at);
CREATE INDEX concierge_messages_user_idx ON concierge_messages (user_id, created_at) WHERE role = 'user';

CREATE TABLE concierge_classifications (
    message_id  uuid PRIMARY KEY REFERENCES concierge_messages (id) ON DELETE CASCADE,
    user_id     uuid NOT NULL,
    classifier  text NOT NULL,
    model       text NOT NULL,
    scores      jsonb NOT NULL,
    tone        text NOT NULL,
    about_mneme double precision NOT NULL,
    has_target  double precision NOT NULL,
    route       text NOT NULL,
    clarify     text NOT NULL,
    uncertain   boolean NOT NULL,
    reason      text NOT NULL,
    latency_ms  integer NOT NULL,
    created_at  timestamptz NOT NULL
);

CREATE INDEX concierge_classifications_created_idx ON concierge_classifications (created_at);

CREATE TABLE concierge_reports (
    id              uuid PRIMARY KEY,
    user_id         uuid NOT NULL,
    conversation_id uuid REFERENCES concierge_conversations (id) ON DELETE SET NULL,
    kind            text NOT NULL CHECK (kind IN ('ui_bug', 'edge_case', 'failed_task')),
    status          text NOT NULL CHECK (status IN ('new', 'seen', 'fixed', 'wontfix')),
    title           text NOT NULL,
    summary         text NOT NULL,
    context         jsonb NOT NULL,
    created_at      timestamptz NOT NULL,
    updated_at      timestamptz NOT NULL
);

CREATE INDEX concierge_reports_status_idx ON concierge_reports (status, created_at DESC);
CREATE INDEX concierge_reports_user_idx ON concierge_reports (user_id);

CREATE TABLE concierge_pending_actions (
    id              uuid PRIMARY KEY,
    user_id         uuid NOT NULL,
    conversation_id uuid NOT NULL REFERENCES concierge_conversations (id) ON DELETE CASCADE,
    kind            text NOT NULL CHECK (kind IN ('delete_cards', 'delete_deck')),
    deck_id         text NOT NULL,
    deck_name       text NOT NULL,
    card_ids        text[] NOT NULL,
    questions       text[] NOT NULL,
    expires_at      timestamptz NOT NULL,
    created_at      timestamptz NOT NULL
);

CREATE INDEX concierge_pending_actions_user_idx ON concierge_pending_actions (user_id);
