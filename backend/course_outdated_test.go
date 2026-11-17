package main

import (
	"database/sql"
	"encoding/json/v2"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"
)

func TestCourseOutdatedLifecycleAndPublicResponse(t *testing.T) {
	app := testApplication(t)
	full := courseImportFixture()
	requireImportResult(t, app, full, CourseImportCreated)
	before := readImportSnapshot(t, app, full.SourceURL)
	old := before.Items["project-1"]
	if err := app.updateCourseItemStatus(old.ID, "completed"); err != nil {
		t.Fatal(err)
	}
	before = readImportSnapshot(t, app, full.SourceURL)
	// 只缺少末尾一项，其他内容和 position 不变；标记本身也应算 updated。
	partial := full
	partial.Items = append([]CourseImportItem(nil), full.Items[:2]...)
	partial.Groups = nil
	requireImportResult(t, app, partial, CourseImportUpdated)
	after := readImportSnapshot(t, app, full.SourceURL)
	expected := before.Items["project-1"]
	expected.IsOutdated = true
	if after.Items["project-1"] != expected {
		t.Fatalf("missing item lost identity/progress: %+v", after.Items["project-1"])
	}
	requireImportResult(t, app, partial, CourseImportUnchanged)
	// 公开 API 返回 JSON 布尔值；排序、学习状态仍保持原样。
	w := getResponse(t, app, "/api/course-editions/"+strconv.Itoa(before.ID)+"/items", http.StatusOK)
	var rows []map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || rows[2]["is_outdated"] != true || rows[0]["is_outdated"] != false || rows[2]["status"] != "completed" {
		t.Fatalf("wrong public flags/order: %s", w.Body.String())
	}
	// 状态仍可独立编辑，不会清除过时标记。
	if err := app.updateCourseItemStatus(old.ID, "in_progress"); err != nil {
		t.Fatal(err)
	}
	if !readImportSnapshot(t, app, full.SourceURL).Items["project-1"].IsOutdated {
		t.Fatal("status edit cleared outdated flag")
	}
	requireImportResult(t, app, full, CourseImportUpdated)
	restored := readImportSnapshot(t, app, full.SourceURL).Items["project-1"]
	expected.IsOutdated = false
	expected.Status = "in_progress"
	if restored != expected {
		t.Fatalf("reappearing item lost identity/progress: %+v", restored)
	}
	requireImportResult(t, app, full, CourseImportUnchanged)
	// 标记写入文件，不依赖当前连接中的临时状态。
	requireImportResult(t, app, partial, CourseImportUpdated)
	var seq int
	var name, path string
	if err := app.db.QueryRow("PRAGMA database_list").Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	if err := app.db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	var outdated bool
	var status string
	if err := reopened.QueryRow("SELECT is_outdated,status FROM learning_items WHERE id=?", old.ID).Scan(&outdated, &status); err != nil {
		t.Fatal(err)
	}
	if !outdated || status != "in_progress" {
		t.Fatal("outdated flag/progress did not persist")
	}
}

func TestCourseOutdatedTransitionsRollBack(t *testing.T) {
	for _, restore := range []bool{false, true} {
		t.Run(map[bool]string{false: "mark", true: "restore"}[restore], func(t *testing.T) {
			app := testApplication(t)
			full := courseImportFixture()
			requireImportResult(t, app, full, CourseImportCreated)
			partial := full
			partial.Items = append([]CourseImportItem(nil), full.Items[:2]...)
			partial.Groups = nil
			if restore {
				requireImportResult(t, app, partial, CourseImportUpdated)
			}
			before := readImportSnapshot(t, app, full.SourceURL)
			input := partial
			if restore {
				input = full
			}
			input.CourseName = "Must roll back"
			if _, err := app.db.Exec(`CREATE TRIGGER fail_outdated BEFORE UPDATE OF is_outdated ON learning_items WHEN NEW.is_outdated != OLD.is_outdated BEGIN SELECT RAISE(ABORT,'test-only flag failure'); END;`); err != nil {
				t.Fatal(err)
			}
			if _, err := app.storeCourse(input); err == nil {
				t.Fatal("expected flag update failure")
			}
			if after := readImportSnapshot(t, app, full.SourceURL); !reflect.DeepEqual(before, after) {
				t.Fatal("partial import escaped rollback")
			}
		})
	}
}

func TestCourseOutdatedFlagsAreScopedAndRollBackAfterLaterFailure(t *testing.T) {
	app := testApplication(t)
	full := courseImportFixture()
	requireImportResult(t, app, full, CourseImportCreated)
	other := courseImportFixture()
	other.SourceURL = "https://example.org/another-edition"
	requireImportResult(t, app, other, CourseImportCreated)
	before := readImportSnapshot(t, app, full.SourceURL)
	otherBefore := readImportSnapshot(t, app, other.SourceURL)
	partial := full
	partial.Items = append([]CourseImportItem(nil), full.Items[:2]...)
	partial.Groups = nil
	input := partial
	input.Items = append(append([]CourseImportItem(nil), partial.Items...), CourseImportItem{Key: "lecture-new", Kind: "lecture", Title: "New lecture", SourceURL: "https://example.org/new"})
	// 缺失标记先成功，后续新增失败时，也必须撤销已写入的标记。
	if _, err := app.db.Exec(`CREATE TRIGGER fail_after_outdated BEFORE INSERT ON learning_items WHEN NEW.item_key='lecture-new' BEGIN SELECT RAISE(ABORT,'test-only insert failure'); END;`); err != nil {
		t.Fatal(err)
	}
	if _, err := app.storeCourse(input); err == nil {
		t.Fatal("expected insert failure after marking an item outdated")
	}
	if after := readImportSnapshot(t, app, full.SourceURL); !reflect.DeepEqual(before, after) {
		t.Fatal("outdated flag escaped rollback")
	}
	requireImportResult(t, app, partial, CourseImportUpdated)
	if after := readImportSnapshot(t, app, other.SourceURL); !reflect.DeepEqual(otherBefore, after) {
		t.Fatal("marking an item outdated changed another course with the same keys")
	}
}

func TestOutdatedMigrationPreservesLegacyRows(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "legacy.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`PRAGMA foreign_keys=ON;
 CREATE TABLE course_editions(id INTEGER PRIMARY KEY);
 CREATE TABLE learning_items(id INTEGER PRIMARY KEY, course_edition_id INTEGER REFERENCES course_editions(id), kind TEXT, title TEXT, status TEXT, position INTEGER);
 INSERT INTO course_editions VALUES(1);
 INSERT INTO learning_items VALUES(7,1,'lecture','Legacy item','completed',8);`)
	if err != nil {
		t.Fatal(err)
	}
	migration, err := os.ReadFile("migrations/003_add_learning_item_outdated.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(string(migration)); err != nil {
		t.Fatal(err)
	}
	var id, edition, position int
	var kind, title, status string
	var outdated bool
	if err = db.QueryRow("SELECT * FROM learning_items").Scan(&id, &edition, &kind, &title, &status, &position, &outdated); err != nil {
		t.Fatal(err)
	}
	if id != 7 || edition != 1 || kind != "lecture" || title != "Legacy item" || status != "completed" || position != 8 || outdated {
		t.Fatal("migration changed old row")
	}
	for _, value := range []any{nil, -1, 2, "true"} {
		if _, err = db.Exec("UPDATE learning_items SET is_outdated=?", value); err == nil {
			t.Fatalf("accepted invalid outdated value: %v", value)
		}
	}
	if _, err = db.Exec("UPDATE learning_items SET is_outdated=1"); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("DELETE FROM course_editions WHERE id=1"); err == nil {
		t.Fatal("migration lost foreign key enforcement")
	}
}
