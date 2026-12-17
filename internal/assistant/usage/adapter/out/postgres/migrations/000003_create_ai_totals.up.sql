CREATE TABLE ai_totals (
    day          date   PRIMARY KEY,
    spent_micros bigint NOT NULL CHECK (spent_micros >= 0)
);

INSERT INTO ai_totals (day, spent_micros)
SELECT day, SUM(spent_micros) FROM ai_usage GROUP BY day;
