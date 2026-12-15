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

func TestReadPublicFriendLinks(t *testing.T) {
	app := testApplication(t)
	links, err := app.readPublicFriendLinks()
	if err != nil || links == nil || len(links) != 0 {
		t.Fatalf("empty table: links=%#v, err=%v", links, err)
	}

	_, err = app.db.Exec(`
		INSERT INTO friend_links
			(id, site_key, name, url, icon_url, source, status, friend_url, pending_ip_key, created_at, updated_at)
		VALUES
			(1, 'a.example', 'A', 'https://a.example/', NULL, 'admin', 'approved', NULL, NULL, 1, 9),
			(2, 'b.example', 'B', 'https://b.example/', NULL, 'visitor', 'pending', 'https://b.example/links', zeroblob(32), 2, 2),
			(3, 'c.example', 'C', 'https://c.example/', NULL, 'visitor', 'rejected', 'https://c.example/links', NULL, 3, 3),
			(4, 'd.example', 'D', 'https://d.example/', NULL, 'admin', 'disabled', NULL, NULL, 4, 4),
			(5, 'e.example', '纸船', 'https://e.example/', 'https://e.example/i.png', 'visitor', 'approved', 'https://e.example/links', NULL, 5, 5)
	`)
	if err != nil {
		t.Fatal(err)
	}
	icon := "https://e.example/i.png"
	want := []publicFriendLink{
		{Name: "纸船", URL: "https://e.example/", IconURL: &icon},
		{Name: "A", URL: "https://a.example/"},
	}
	links, err = app.readPublicFriendLinks()
	if err != nil || !reflect.DeepEqual(links, want) {
		t.Fatalf("published links in descending ID order: got %+v, want %+v, err=%v", links, want, err)
	}

	if _, err := app.db.Exec("UPDATE friend_links SET status = 'disabled' WHERE id = 5"); err != nil {
		t.Fatal(err)
	}
	// 关闭空闲连接，下一次查询从同一临时数据库重新读取。
	app.db.SetMaxIdleConns(0)
	links, err = app.readPublicFriendLinks()
	if err != nil || !reflect.DeepEqual(links, want[1:]) {
		t.Fatalf("after disabling and reconnecting: links=%+v, err=%v", links, err)
	}
	if _, err := app.db.Exec("DROP TABLE friend_links"); err != nil {
		t.Fatal(err)
	}
	if links, err := app.readPublicFriendLinks(); err == nil || links != nil {
		t.Fatalf("missing table: links=%+v, err=%v", links, err)
	}
}

func TestReadPublicFriendLinksRejectsPartialResults(t *testing.T) {
	app := testApplication(t)
	// 倒序读取时第一行正常，第二行用整数溢出模拟遍历中断。
	_, err := app.db.Exec(`
		INSERT INTO friend_links (site_key, name, url, source, status, created_at, updated_at)
		VALUES ('a.example', 'A', 'https://a.example/', 'admin', 'approved', 1, 1),
		       ('b.example', 'B', 'https://b.example/', 'admin', 'approved', 2, 2);
		CREATE TEMP VIEW friend_links AS
		SELECT id, url, CASE WHEN id = 1 THEN abs(-9223372036854775808) ELSE name END AS name, icon_url, status
		FROM main.friend_links;
	`)
	if err != nil {
		t.Fatal(err)
	}
	if links, err := app.readPublicFriendLinks(); err == nil || links != nil {
		t.Fatalf("interrupted read: links=%+v, err=%v", links, err)
	}
}
