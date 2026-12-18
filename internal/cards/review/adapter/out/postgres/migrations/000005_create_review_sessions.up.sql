CREATE TABLE review_sessions (
    user_id uuid NOT NULL,
    deck_id uuid NOT NULL,
    kind text NOT NULL CHECK (kind IN ('due', 'round')),
    cards uuid[] NOT NULL,
    repeats uuid[] NOT NULL,
    reviewed integer NOT NULL CHECK (reviewed >= 0),
    steps integer NOT NULL CHECK (steps >= 0),
    version integer NOT NULL CHECK (version >= 0),
    started_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (user_id, deck_id)
);

CREATE TABLE review_session_steps (
    user_id uuid NOT NULL,
    deck_id uuid NOT NULL,
    seq integer NOT NULL CHECK (seq > 0),
    card_id uuid NOT NULL,
    log_id uuid NOT NULL,
    before jsonb,
    after_reviewed_at timestamptz NOT NULL,
    requeued boolean NOT NULL,
    repeats uuid[] NOT NULL,
    reviewed integer NOT NULL CHECK (reviewed >= 0),
    PRIMARY KEY (user_id, deck_id, seq),
    FOREIGN KEY (user_id, deck_id) REFERENCES review_sessions (user_id, deck_id) ON DELETE CASCADE
);
