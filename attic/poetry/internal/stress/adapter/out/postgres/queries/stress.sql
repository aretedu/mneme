-- name: LookupWords :many
SELECT word, variants FROM stress_words WHERE word = ANY(sqlc.arg(words)::text[]);

-- name: GetDictionary :one
SELECT digest, words, loaded_at FROM stress_dictionary WHERE id = 1;

-- name: ClearLoad :exec
TRUNCATE stress_words_load;

-- name: LoadWords :copyfrom
INSERT INTO stress_words_load (word, variant) VALUES ($1, $2);

-- name: ClearWords :exec
DELETE FROM stress_words;

-- name: PublishLoad :execrows
INSERT INTO stress_words (word, variants)
SELECT word, string_agg(DISTINCT variant, ';' ORDER BY variant)
FROM stress_words_load
GROUP BY word;

-- name: SaveDictionary :exec
INSERT INTO stress_dictionary (id, digest, words, loaded_at)
VALUES (1, $1, $2, $3)
ON CONFLICT (id) DO UPDATE SET digest = EXCLUDED.digest, words = EXCLUDED.words, loaded_at = EXCLUDED.loaded_at;

-- name: TryLoadLock :one
SELECT pg_try_advisory_xact_lock(7712001)::boolean AS locked;
