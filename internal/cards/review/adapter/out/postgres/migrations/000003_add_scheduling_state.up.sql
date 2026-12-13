ALTER TABLE review_states
    ADD COLUMN stability double precision NOT NULL DEFAULT 0 CHECK (stability >= 0),
    ADD COLUMN difficulty double precision NOT NULL DEFAULT 0 CHECK (difficulty >= 0 AND difficulty <= 10),
    ADD COLUMN streak integer NOT NULL DEFAULT 0 CHECK (streak >= 0),
    ADD COLUMN reviews integer NOT NULL DEFAULT 0 CHECK (reviews >= 0),
    ADD COLUMN retired_at timestamptz;

UPDATE review_states s
SET streak = s.repetitions,
    reviews = (SELECT count(*) FROM review_log l WHERE l.user_id = s.user_id AND l.card_id = s.card_id);

ALTER TABLE review_log
    ADD COLUMN algorithm text NOT NULL DEFAULT 'sm2',
    ADD COLUMN stability double precision NOT NULL DEFAULT 0,
    ADD COLUMN difficulty double precision NOT NULL DEFAULT 0;
