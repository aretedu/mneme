DROP INDEX IF EXISTS card_images_file_id_idx;
ALTER TABLE card_images ADD COLUMN object_key text;
UPDATE card_images SET object_key = 'cards/' || user_id || '/' || id;
ALTER TABLE card_images ALTER COLUMN object_key SET NOT NULL;
ALTER TABLE card_images ADD CONSTRAINT card_images_object_key_key UNIQUE (object_key);
ALTER TABLE card_images ADD CONSTRAINT card_images_object_key_check CHECK (object_key <> '');
ALTER TABLE card_images DROP COLUMN file_id;
