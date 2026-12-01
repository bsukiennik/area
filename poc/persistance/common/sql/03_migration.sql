-- Migration: add two new fields to `users`.
-- The migration script checks the existing columns first, so re-running is safe.

-- Defaults are applied explicitly below: SQLite forbids CURRENT_TIMESTAMP
-- as an ADD COLUMN default, PostgreSQL/MySQL accept it but we stay portable.
ALTER TABLE users ADD COLUMN created_at TIMESTAMP;
ALTER TABLE users ADD COLUMN is_active  BOOLEAN DEFAULT TRUE;

UPDATE users SET created_at = CURRENT_TIMESTAMP WHERE created_at IS NULL;
