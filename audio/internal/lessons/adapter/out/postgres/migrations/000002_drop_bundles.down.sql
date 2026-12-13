ALTER TABLE jobs
    ADD COLUMN clips integer NOT NULL DEFAULT 0 CHECK (clips >= 0),
    DROP CONSTRAINT jobs_kind_check,
    ADD CONSTRAINT jobs_kind_check CHECK (kind IN ('lesson', 'bundle'));
