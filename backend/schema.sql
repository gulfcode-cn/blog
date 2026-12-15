-- 只用于空数据库；已有数据库需使用对应迁移，不能重跑本脚本。
PRAGMA foreign_keys = ON;

CREATE TABLE course_editions (
    id INTEGER PRIMARY KEY,
    course_name TEXT NOT NULL,
    edition_label TEXT NOT NULL,
    source_url TEXT NOT NULL UNIQUE
);

-- 一个课程版本可以有多个分组；组只组织学习项，没有学习状态。
CREATE TABLE course_groups (
    id INTEGER PRIMARY KEY,
    course_edition_id INTEGER NOT NULL,
    group_key TEXT NOT NULL CHECK (length(trim(group_key)) > 0),
    title TEXT NOT NULL,
    UNIQUE (course_edition_id, group_key),
    -- 为下方“课程版本 + 组编号”的联合外键提供唯一目标。
    UNIQUE (course_edition_id, id),
    FOREIGN KEY (course_edition_id) REFERENCES course_editions(id)
);

CREATE TABLE learning_items (
    id INTEGER PRIMARY KEY,
    course_edition_id INTEGER NOT NULL,
    kind TEXT NOT NULL CHECK (kind IN ('lecture', 'lab', 'homework', 'project')),
    title TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('not_started', 'in_progress', 'completed')),
    position INTEGER NOT NULL DEFAULT 0 CHECK (position >= 0),
    -- 是否缺席于最近一次成功导入，与学习状态无关。
    is_outdated INTEGER NOT NULL DEFAULT 0 CHECK (is_outdated IN (0, 1)),
    -- NULL 仅用于尚无稳定 key 的开发/历史记录；正式导入必须提供 key。
    item_key TEXT CHECK (item_key IS NULL OR length(trim(item_key)) > 0),
    source_url TEXT NOT NULL DEFAULT '',
    -- NULL 表示不分组；文件中的 group_key 在导入时转换成组编号。
    group_id INTEGER,
    UNIQUE (course_edition_id, item_key),
    FOREIGN KEY (course_edition_id) REFERENCES course_editions(id),
    -- 同时检查课程版本，防止关联到另一门课程的组。
    FOREIGN KEY (course_edition_id, group_id)
        REFERENCES course_groups(course_edition_id, id)
);

CREATE TABLE admin_sessions (
    token_hash TEXT PRIMARY KEY,
    expires_at INTEGER NOT NULL
);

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

CREATE TABLE friend_links (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    site_key TEXT NOT NULL CHECK (length(site_key) > 0),
    name TEXT NOT NULL CHECK (length(trim(name)) BETWEEN 1 AND 30),
    url TEXT NOT NULL CHECK (length(CAST(url AS BLOB)) BETWEEN 1 AND 2048),
    friend_url TEXT CHECK (friend_url IS NULL OR
        length(CAST(friend_url AS BLOB)) BETWEEN 1 AND 2048),
    icon_url TEXT CHECK (icon_url IS NULL OR
        length(CAST(icon_url AS BLOB)) BETWEEN 1 AND 2048),
    source TEXT NOT NULL CHECK (source IN ('visitor', 'admin')),
    status TEXT NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'approved', 'rejected', 'disabled')),
    version INTEGER NOT NULL DEFAULT 1 CHECK (version >= 1),
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL,
    pending_ip_key BLOB,
    notify_after INTEGER,
    notify_failures INTEGER NOT NULL DEFAULT 0 CHECK (notify_failures >= 0),
    notified_at INTEGER,
    CHECK (source <> 'visitor' OR friend_url IS NOT NULL),
    CHECK (
        (status = 'pending' AND source = 'visitor'
         AND typeof(pending_ip_key) = 'blob' AND length(pending_ip_key) = 32
         AND ((notify_after IS NULL AND notified_at IS NULL AND notify_failures = 0)
           OR (notify_after IS NOT NULL AND notified_at IS NULL)
           OR (notify_after IS NULL AND notified_at IS NOT NULL)))
        OR
        (status <> 'pending' AND pending_ip_key IS NULL AND notify_after IS NULL)
    )
);

CREATE UNIQUE INDEX friend_links_one_active_site
    ON friend_links(site_key)
    WHERE status IN ('pending', 'approved');

CREATE UNIQUE INDEX friend_links_one_pending_ip
    ON friend_links(pending_ip_key)
    WHERE status = 'pending';
