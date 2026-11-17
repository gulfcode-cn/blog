-- 004：升级已完成 001/002/003、尚无导入字段和 course_groups 的旧开发库。
-- 先备份，再在独立 CLI 中执行：sqlite3 -bail data/blog.db < migrations/004_add_course_import_structure.sql
-- 只执行一次；遇错须停止并回滚。Go 执行脚本时也须显式处理回滚。
-- 本版本没有指向 learning_items 的外键，也没有依赖它的视图、触发器或自定义索引。
-- 如自行新增过这些对象，应先调整迁移，不能直接套用此脚本。
PRAGMA foreign_keys = ON;
BEGIN IMMEDIATE;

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

CREATE TABLE learning_items_new (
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

-- 显式复制所有旧列；保留编号、学习状态、位置与已过时标记。
-- 不猜测历史任务的 key、链接或分组，新列使用 NULL / '' / NULL 默认值。
INSERT INTO learning_items_new (
    id, course_edition_id, kind, title, status, position, is_outdated
)
SELECT id, course_edition_id, kind, title, status, position, is_outdated
FROM learning_items;

-- 数据复制成功后才替换旧表；以上步骤与替换都在同一个事务内。
DROP TABLE learning_items;
ALTER TABLE learning_items_new RENAME TO learning_items;
COMMIT;
