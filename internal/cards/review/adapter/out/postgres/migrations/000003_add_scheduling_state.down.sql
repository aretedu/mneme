ALTER TABLE review_log
    DROP COLUMN difficulty,
    DROP COLUMN stability,
    DROP COLUMN algorithm;

ALTER TABLE review_states
    DROP COLUMN retired_at,
    DROP COLUMN reviews,
    DROP COLUMN streak,
    DROP COLUMN difficulty,
    DROP COLUMN stability;
