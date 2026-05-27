-- Extend users table with profile fields required by the audit.
-- Note: first_name and last_name were already added in migration 004.
-- age and gender (added in 004) are kept in DB but no longer used in the domain.
ALTER TABLE users ADD COLUMN date_of_birth TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN avatar    TEXT;
ALTER TABLE users ADD COLUMN nickname  TEXT;
ALTER TABLE users ADD COLUMN about_me  TEXT;
ALTER TABLE users ADD COLUMN is_public INTEGER NOT NULL DEFAULT 1;
