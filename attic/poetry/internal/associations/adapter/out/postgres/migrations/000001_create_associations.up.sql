CREATE TABLE associations (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL,
    poem_id uuid NOT NULL,
    line_start integer NOT NULL CHECK (line_start >= 0),
    line_end integer NOT NULL,
    anchor text NOT NULL,
    detached boolean NOT NULL,
    drawing jsonb NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    CHECK (line_end >= line_start)
);

CREATE INDEX associations_poem_idx ON associations (user_id, poem_id, line_start);
