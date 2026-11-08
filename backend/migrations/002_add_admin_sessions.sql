PRAGMA foreign_keys = ON;
BEGIN IMMEDIATE;

CREATE TABLE admin_sessions (
    token_hash TEXT PRIMARY KEY,
    expires_at INTEGER NOT NULL
);
COMMIT;
