CREATE TABLE stanza_progress (
    user_id uuid NOT NULL,
    poem_id uuid NOT NULL,
    stanza_key text NOT NULL,
    stage text NOT NULL CHECK (stage IN ('read', 'fade1', 'fade2', 'letters', 'images', 'recall', 'chain', 'learned')),
    ease double precision NOT NULL,
    interval_days integer NOT NULL CHECK (interval_days >= 0),
    repetitions integer NOT NULL CHECK (repetitions >= 0),
    lapses integer NOT NULL CHECK (lapses >= 0),
    due_at timestamptz,
    reviewed_at timestamptz,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (user_id, poem_id, stanza_key)
);

CREATE INDEX stanza_progress_due_idx ON stanza_progress (user_id, due_at) WHERE stage = 'learned';

CREATE TABLE learning_log (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL,
    poem_id uuid NOT NULL,
    stanza_key text NOT NULL,
    stage text NOT NULL,
    grade smallint NOT NULL CHECK (grade BETWEEN 1 AND 4),
    answered_at timestamptz NOT NULL
);

CREATE INDEX learning_log_user_idx ON learning_log (user_id, answered_at);
CREATE INDEX learning_log_poem_idx ON learning_log (user_id, poem_id);
