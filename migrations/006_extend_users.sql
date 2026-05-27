-- Extend users table with profile fields required by the audit
ALTER TABLE users ADD COLUMN first_name TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN last_name  TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN date_of_birth TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN avatar    TEXT;
ALTER TABLE users ADD COLUMN nickname  TEXT;
ALTER TABLE users ADD COLUMN about_me  TEXT;
ALTER TABLE users ADD COLUMN is_public INTEGER NOT NULL DEFAULT 1;
