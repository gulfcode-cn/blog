package main

import (
	"database/sql"
	"errors"
	"fmt"
	"slices"
)

var errInvalidStatus = errors.New("invalid status")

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
