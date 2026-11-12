package main

import (
	"database/sql"
	"errors"
	"fmt"
	"slices"
)

var errInvalidStatus = errors.New("invalid status")

// errInvalidCourseImport 标记课程输入错误，供 handler 映射为 400。
var errInvalidCourseImport = errors.New("invalid course import")

// readCourseEditions 按 ID 读取全部课程版本，无记录时返回非 nil 空切片。
func (app *application) readCourseEditions() ([]CourseEdition, error) {
	rows, err := app.db.Query("SELECT id, course_name, edition_label, source_url FROM course_editions ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	courses := make([]CourseEdition, 0)
	for rows.Next() {
		var course CourseEdition
		if err := rows.Scan(&course.ID, &course.CourseName, &course.EditionLabel, &course.SourceURL); err != nil {
			return nil, err
		}
		courses = append(courses, course)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return courses, nil
}

// readCourseItems 读取指定课程的清单；课程不存在时返回 sql.ErrNoRows，
// 课程存在但没有学习项时返回空切片。数据库层不决定 HTTP 状态码。
func (app *application) readCourseItems(courseEditionID int) ([]CourseItem, error) {
	var existingID int
	if err := app.db.QueryRow("SELECT id FROM course_editions WHERE id = ?", courseEditionID).Scan(&existingID); err != nil {
		return nil, err
	}
	// ? 是参数占位符：Go 值单独传入，不能把 Go 变量名直接写进 SQL。
	rows, err := app.db.Query(`
		SELECT id, course_edition_id, kind, title, status, position
		FROM learning_items
		WHERE course_edition_id = ?
		ORDER BY position, id`, courseEditionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]CourseItem, 0)
	for rows.Next() {
		var item CourseItem
		if err := rows.Scan(&item.ID, &item.CourseEditionID, &item.Kind, &item.Title, &item.Status, &item.Position); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

// updateCourseItemStatus 修改指定学习项的状态；学习项不存在时返回 sql.ErrNoRows。
// 重复设置为当前状态也视为成功。
func (app *application) updateCourseItemStatus(itemID int, status string) error {
	if itemID <= 0 {
		return fmt.Errorf("item id must be positive")
	}
	if !slices.Contains([]string{"in_progress", "completed", "not_started"}, status) {
		return errInvalidStatus
	}
	result, err := app.db.Exec(`
		UPDATE learning_items
		SET status = ?
		WHERE id = ?`, status, itemID)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return sql.ErrNoRows // 学习项不存在
	}
	return nil
}

// storeCourse 在一个事务中新增课程版本、分组和学习项；失败时撤销本次写入。
// 调用前由 handler 规范化并校验输入；目前只支持新增，不处理重复导入。
func (app *application) storeCourse(course CourseImport) error {
	tx, err := app.db.Begin()
	if err != nil {
		return fmt.Errorf("begin course import: %w", err)
	}
	// 提前返回时回滚；Commit 成功后，此调用不会撤销已提交的数据。
	defer tx.Rollback()

	result, err := tx.Exec(`
		INSERT INTO course_editions (course_name, edition_label, source_url)
		VALUES (?, ?, ?);
	`, course.CourseName, course.EditionLabel, course.SourceURL)
	if err != nil {
		return fmt.Errorf("insert course edition: %w", err)
	}
	courseEditionID, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("get inserted course edition ID: %w", err)
	}
	// 将文件中的分组 key 映射为数据库生成的分组 ID。
	groupIDs := make(map[string]int64)
	for _, group := range course.Groups {
		result, err := tx.Exec(`
			INSERT INTO course_groups (course_edition_id, group_key, title)
			VALUES (?, ?, ?);
		`, courseEditionID, group.Key, group.Title)
		if err != nil {
			return fmt.Errorf("insert course group: %w", err)
		}
		id, err := result.LastInsertId()
		if err != nil {
			return fmt.Errorf("get inserted course group ID: %w", err)
		}
		groupIDs[group.Key] = id
	}
	for position, item := range course.Items {
		// 无分组时保持 nil，作为 SQL NULL 写入；数组下标作为展示顺序。
		var groupID any
		if item.GroupKey != "" {
			id, ok := groupIDs[item.GroupKey]
			if !ok {
				return invalidCourseField(fmt.Sprintf("items[%d].group_key", position), "must refer to a key in groups")
			}
			groupID = id
		}
		if _, err := tx.Exec(`
			INSERT INTO learning_items (
			course_edition_id, kind, title,
			status, item_key, source_url,
			group_id, position
			)
			VALUES (
			?, ?, ?,
			?, ?, ?,
			?, ?)
		`,
			courseEditionID, item.Kind, item.Title,
			"not_started", item.Key, item.SourceURL,
			groupID, position,
		); err != nil {
			return fmt.Errorf("insert learning item at position %d: %w", position, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit course import: %w", err)
	}
	return nil
}
