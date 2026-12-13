CREATE TABLE stress_words (
    word text PRIMARY KEY,
    variants text NOT NULL
);

CREATE UNLOGGED TABLE stress_words_load (
    word text NOT NULL,
    variant text NOT NULL
);

CREATE TABLE stress_dictionary (
    id smallint PRIMARY KEY CHECK (id = 1),
    digest text NOT NULL,
    words integer NOT NULL,
    loaded_at timestamptz NOT NULL
);
