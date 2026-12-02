-- Table used by the query-time benchmark (kept separate from `users`).
CREATE TABLE IF NOT EXISTS bench_items (
    id       INTEGER PRIMARY KEY,
    name     VARCHAR(100) NOT NULL,
    email    VARCHAR(200) NOT NULL,
    category INTEGER NOT NULL,
    score    INTEGER NOT NULL
);
