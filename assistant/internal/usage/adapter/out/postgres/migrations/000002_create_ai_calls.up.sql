CREATE TABLE ai_calls (
    id            uuid        PRIMARY KEY,
    user_id       uuid        NOT NULL,
    at            timestamptz NOT NULL,
    model         text        NOT NULL,
    feature       text        NOT NULL,
    input_tokens  integer     NOT NULL CHECK (input_tokens >= 0),
    output_tokens integer     NOT NULL CHECK (output_tokens >= 0),
    micros        bigint      NOT NULL CHECK (micros >= 0)
);

CREATE INDEX ai_calls_user_idx ON ai_calls (user_id, at DESC, id DESC);
CREATE INDEX ai_calls_at_idx ON ai_calls (at);
