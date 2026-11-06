-- 用于空数据库的完整建表脚本；已有数据库改名请使用 migrations 中的脚本。
PRAGMA foreign_keys = ON;

CREATE TABLE course_editions (
    id INTEGER PRIMARY KEY,
    course_name TEXT NOT NULL,
    edition_label TEXT NOT NULL,
    source_url TEXT NOT NULL UNIQUE
);

CREATE TABLE learning_items (
    id INTEGER PRIMARY KEY,
    course_edition_id INTEGER NOT NULL,
    kind TEXT NOT NULL CHECK (kind IN ('lecture', 'homework', 'project')),
    title TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('not_started', 'in_progress', 'completed')),
    position INTEGER NOT NULL DEFAULT 0 CHECK (position >= 0),
    FOREIGN KEY (course_edition_id) REFERENCES course_editions(id)
);

CREATE TABLE admin_sessions (
    token_hash TEXT PRIMARY KEY,
    expires_at INTEGER NOT NULL
);
