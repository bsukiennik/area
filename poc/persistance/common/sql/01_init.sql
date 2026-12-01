-- Base schema + seed data for the relational databases.
-- Works unchanged on SQLite, PostgreSQL and MySQL.

CREATE TABLE IF NOT EXISTS users (
    id    INTEGER PRIMARY KEY,
    name  VARCHAR(100) NOT NULL,
    email VARCHAR(200) NOT NULL
);

-- Idempotent seed: only insert a row when its email is not present yet.
INSERT INTO users (id, name, email)
SELECT 1, 'Alice', 'alice@example.com'
WHERE NOT EXISTS (SELECT 1 FROM users WHERE email = 'alice@example.com');

INSERT INTO users (id, name, email)
SELECT 2, 'Bob', 'bob@example.com'
WHERE NOT EXISTS (SELECT 1 FROM users WHERE email = 'bob@example.com');

INSERT INTO users (id, name, email)
SELECT 3, 'Carol', 'carol@example.com'
WHERE NOT EXISTS (SELECT 1 FROM users WHERE email = 'carol@example.com');
