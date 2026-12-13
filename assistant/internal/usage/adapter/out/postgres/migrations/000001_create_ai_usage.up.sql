CREATE TABLE ai_usage (
    user_id      uuid   NOT NULL,
    day          date   NOT NULL,
    spent_micros bigint NOT NULL CHECK (spent_micros >= 0),
    PRIMARY KEY (user_id, day)
);

CREATE INDEX ai_usage_day_idx ON ai_usage (day);
