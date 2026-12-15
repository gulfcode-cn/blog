PRAGMA foreign_keys = ON;
BEGIN IMMEDIATE;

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

COMMIT;
