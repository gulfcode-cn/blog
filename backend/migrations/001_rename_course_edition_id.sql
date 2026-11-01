-- 仅对仍有 edition_id 列的旧数据库执行一次；新数据库直接使用 schema.sql。
PRAGMA foreign_keys = ON;
BEGIN IMMEDIATE;
ALTER TABLE learning_items RENAME COLUMN edition_id TO course_edition_id;
COMMIT;
