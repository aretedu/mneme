CREATE TABLE review_settings (
    user_id uuid NOT NULL,
    deck_id uuid NOT NULL,
    algorithm text NOT NULL CHECK (algorithm IN ('auto', 'sm2', 'fsrs', 'leitner')),
    retire_after integer NOT NULL CHECK (retire_after BETWEEN 0 AND 20),
    retention double precision NOT NULL CHECK (retention BETWEEN 0.7 AND 0.97),
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (user_id, deck_id)
);
