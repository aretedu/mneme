CREATE FUNCTION pg_temp.without_voice(doc jsonb) RETURNS jsonb
LANGUAGE sql IMMUTABLE AS $$
    SELECT jsonb_set(doc, '{blocks}', COALESCE(
        (SELECT jsonb_agg(block ORDER BY n)
         FROM jsonb_array_elements(doc -> 'blocks') WITH ORDINALITY AS t(block, n)
         WHERE NOT (block ->> 'type' = 'plugin' AND block ->> 'plugin' = 'voice')),
        '[]'::jsonb))
$$;

UPDATE cards
SET front = pg_temp.without_voice(front),
    back = pg_temp.without_voice(back)
WHERE front @? '$.blocks[*] ? (@.plugin == "voice")'
   OR back @? '$.blocks[*] ? (@.plugin == "voice")';
