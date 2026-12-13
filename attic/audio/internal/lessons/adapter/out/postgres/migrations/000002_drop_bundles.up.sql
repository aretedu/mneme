DELETE FROM jobs WHERE kind = 'bundle';

ALTER TABLE jobs
    DROP CONSTRAINT jobs_kind_check,
    ADD CONSTRAINT jobs_kind_check CHECK (kind = 'lesson'),
    DROP COLUMN clips;
