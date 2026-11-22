PRAGMA foreign_keys = ON;
BEGIN IMMEDIATE;

CREATE TABLE contribution_calendar (
    login TEXT PRIMARY KEY,
    covered_from TEXT NOT NULL,
    covered_through TEXT NOT NULL,
    synced_at INTEGER NOT NULL
);

CREATE TABLE day (
    contributor_login TEXT NOT NULL,
    date TEXT NOT NULL,
    contribution_count INTEGER NOT NULL DEFAULT 0 CHECK (contribution_count >= 0),
    contribution_level TEXT NOT NULL CHECK (contribution_level IN ('NONE', 'FIRST_QUARTILE', 'SECOND_QUARTILE', 'THIRD_QUARTILE', 'FOURTH_QUARTILE')),
    PRIMARY KEY (contributor_login, date), -- 支持按账号查询日期范围
    FOREIGN KEY (contributor_login) REFERENCES contribution_calendar(login)
);

COMMIT;
