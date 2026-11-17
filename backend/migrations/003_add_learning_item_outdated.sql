-- 仅对缺少 is_outdated 列的已有 learning_items 表执行一次。
-- 兼容旧开发表和已有导入列的表；不会补齐其他尚未迁移的导入结构。
PRAGMA foreign_keys = ON;
BEGIN IMMEDIATE;
ALTER TABLE learning_items
    ADD COLUMN is_outdated INTEGER NOT NULL DEFAULT 0 CHECK (is_outdated IN (0, 1));
COMMIT;
