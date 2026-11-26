PRAGMA foreign_keys = ON;
BEGIN IMMEDIATE;

CREATE TABLE repository (
    id INTEGER PRIMARY KEY,
    login TEXT NOT NULL,
    name TEXT NOT NULL,
    html_url TEXT NOT NULL,
    created_at INTEGER NOT NULL,
    description TEXT,
    language TEXT,
    selected INTEGER NOT NULL DEFAULT 0 CHECK (selected IN (0, 1))
);

COMMIT;
