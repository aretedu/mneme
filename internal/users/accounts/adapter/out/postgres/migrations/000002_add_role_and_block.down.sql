DROP INDEX IF EXISTS users_created_at_idx;
DROP INDEX IF EXISTS identities_email_idx;
ALTER TABLE users DROP COLUMN blocked_reason, DROP COLUMN blocked_at, DROP COLUMN role;
