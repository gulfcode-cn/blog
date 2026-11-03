package main

import (
	"database/sql"
	"errors"
	"reflect"
	"testing"
)

func TestUpdateCourseItemStatus(t *testing.T) {
	app := testApplication(t)
	before, err := app.readCourseItems(1)
	if err != nil {
		t.Fatal(err)
	}
	for _, status := range []string{"in_progress", "completed", "not_started", "completed"} {
		// 同一状态连续设置两次，均应成功。
		for range 2 {
			if err := app.updateCourseItemStatus(1, status); err != nil {
				t.Fatalf("set %s: %v", status, err)
			}
		}
		items, err := app.readCourseItems(1)
		want := append([]CourseItem(nil), before...)
		want[0].Status = status
		if err != nil || !reflect.DeepEqual(items, want) {
			t.Fatalf("unexpected update: %+v; err=%v", items, err)
		}
	}

	// 关闭并重新打开同一个临时数据库，确认状态确实写入文件。
	var sequence int
	var name, path string
	if err := app.db.QueryRow("PRAGMA database_list").Scan(&sequence, &name, &path); err != nil {
		t.Fatal(err)
	}
	if err := app.db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var status string
	if err := db.QueryRow("SELECT status FROM learning_items WHERE id = 1").Scan(&status); err != nil || status != "completed" {
		t.Fatalf("saved status=%q; err=%v", status, err)
	}
}

func TestUpdateCourseItemStatusErrors(t *testing.T) {
	app := testApplication(t)
	before, err := app.readCourseItems(1)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id     int
		status string
	}{
		{0, "completed"},
		{-1, "completed"},
		{1, ""},
		{1, "done"},
	} {
		if err := app.updateCourseItemStatus(tc.id, tc.status); err == nil {
			t.Fatalf("invalid input accepted: %+v", tc)
		}
	}
	if err := app.updateCourseItemStatus(999, "completed"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing item: got %v, want sql.ErrNoRows", err)
	}
	after, err := app.readCourseItems(1)
	if err != nil || !reflect.DeepEqual(after, before) {
		t.Fatalf("failed updates changed data: %+v; err=%v", after, err)
	}
	if err := app.db.Close(); err != nil {
		t.Fatal(err)
	}
	if err := app.updateCourseItemStatus(1, "completed"); err == nil {
		t.Fatal("database failure reported as success")
	}
}
