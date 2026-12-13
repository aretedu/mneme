CREATE TABLE review_log (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL,
    card_id uuid NOT NULL,
    grade smallint NOT NULL CHECK (grade BETWEEN 1 AND 4),
    was_new boolean NOT NULL,
    previous_interval_days integer NOT NULL CHECK (previous_interval_days >= 0),
    interval_days integer NOT NULL CHECK (interval_days >= 0),
    ease double precision NOT NULL CHECK (ease >= 1.3),
    reviewed_at timestamptz NOT NULL
);

CREATE INDEX review_log_user_id_reviewed_at_idx ON review_log (user_id, reviewed_at);
CREATE INDEX review_log_user_id_card_id_idx ON review_log (user_id, card_id);
