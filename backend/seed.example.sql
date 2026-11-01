PRAGMA foreign_keys = ON;
-- 只用于新建的空数据库，先建立被学习项引用的课程版本；不要重复执行。
BEGIN;
INSERT INTO course_editions (id, course_name, edition_label, source_url)
VALUES (1, 'CS168', 'Spring 2025', 'https://sp25.cs168.io/');
INSERT INTO learning_items
    (course_edition_id, kind, title, status, position)
VALUES
    (1, 'lecture', '开发样例 Lecture 1', 'not_started', 1);
INSERT INTO learning_items
    (course_edition_id, kind, title, status, position)
VALUES
    (1, 'homework', '开发样例 Homework 1', 'in_progress', 2);
INSERT INTO learning_items
    (course_edition_id, kind, title, status, position)
VALUES
    (1, 'project', '开发样例 Project 1', 'completed', 3);
COMMIT;
