ALTER TABLE card_images ADD COLUMN file_id uuid;
UPDATE card_images SET file_id = id;
ALTER TABLE card_images ALTER COLUMN file_id SET NOT NULL;
ALTER TABLE card_images DROP COLUMN object_key;
CREATE UNIQUE INDEX card_images_file_id_idx ON card_images (file_id);
