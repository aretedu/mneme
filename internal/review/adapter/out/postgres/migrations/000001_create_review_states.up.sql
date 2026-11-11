CREATE TABLE review_states (
    user_id uuid NOT NULL,
    card_id uuid NOT NULL,
    ease double precision NOT NULL CHECK (ease >= 1.3),
    interval_days integer NOT NULL CHECK (interval_days >= 0),
    repetitions integer NOT NULL CHECK (repetitions >= 0),
    lapses integer NOT NULL CHECK (lapses >= 0),
    due_at timestamptz NOT NULL,
    reviewed_at timestamptz NOT NULL,
    PRIMARY KEY (user_id, card_id)
);
