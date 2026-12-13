CREATE FUNCTION pg_temp.text_document(value text) RETURNS jsonb
LANGUAGE sql IMMUTABLE AS $$
    SELECT jsonb_build_object('blocks', COALESCE(
        (SELECT jsonb_agg(jsonb_build_object('type', 'paragraph', 'content',
                jsonb_build_array(jsonb_build_object('type', 'text', 'text', rtrim(line, E' \t')))) ORDER BY n)
         FROM unnest(string_to_array(replace(value, E'\r', ''), E'\n')) WITH ORDINALITY AS t(line, n)
         WHERE btrim(line) <> ''),
        '[]'::jsonb))
$$;

ALTER TABLE cards ADD COLUMN front jsonb, ADD COLUMN back jsonb;
UPDATE cards SET front = pg_temp.text_document(title), back = pg_temp.text_document(content);
ALTER TABLE cards
    ALTER COLUMN front SET NOT NULL,
    ALTER COLUMN back SET NOT NULL,
    ADD CONSTRAINT cards_front_document CHECK (jsonb_typeof(front -> 'blocks') = 'array'),
    ADD CONSTRAINT cards_back_document CHECK (jsonb_typeof(back -> 'blocks') = 'array');
