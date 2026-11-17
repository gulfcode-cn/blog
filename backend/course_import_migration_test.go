package main

import (
	"database/sql"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// 建立 003 之后的旧结构，使用虚构会话，绝不读取工作库或实际凭证。
func legacyImportDatabase(t *testing.T) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "legacy.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	_, err = db.Exec(`PRAGMA foreign_keys=ON;
 CREATE TABLE course_editions(id INTEGER PRIMARY KEY, course_name TEXT NOT NULL, edition_label TEXT NOT NULL, source_url TEXT NOT NULL UNIQUE);
 CREATE TABLE admin_sessions(token_hash TEXT PRIMARY KEY, expires_at INTEGER NOT NULL);
 CREATE TABLE learning_items(
 id INTEGER PRIMARY KEY, course_edition_id INTEGER NOT NULL REFERENCES course_editions(id),
 kind TEXT NOT NULL CHECK(kind IN ('lecture','homework','project')), title TEXT NOT NULL,
 status TEXT NOT NULL CHECK(status IN ('not_started','in_progress','completed')),
 position INTEGER NOT NULL DEFAULT 0 CHECK(position>=0),
 is_outdated INTEGER NOT NULL DEFAULT 0 CHECK(is_outdated IN (0,1)));
 INSERT INTO course_editions VALUES(1,'Legacy course','Test','https://example.com/legacy');
 INSERT INTO admin_sessions VALUES('fictional-session',12345);
 INSERT INTO learning_items VALUES(7,1,'lecture','Legacy item','completed',8,1);`)
	if err != nil {
		t.Fatal(err)
	}
	return db, path
}

func TestCourseImportMigrationPreservesDataAndEnforcesConstraints(t *testing.T) {
	db, _ := legacyImportDatabase(t)
	script, err := os.ReadFile("migrations/004_add_course_import_structure.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(string(script)); err != nil {
		db.Exec("ROLLBACK")
		t.Fatal(err)
	}
	var id, edition, position int
	var kind, title, status, url string
	var outdated bool
	var key sql.NullString
	var group sql.NullInt64
	if err = db.QueryRow("SELECT * FROM learning_items").Scan(&id, &edition, &kind, &title, &status, &position, &outdated, &key, &url, &group); err != nil {
		t.Fatal(err)
	}
	if id != 7 || edition != 1 || kind != "lecture" || title != "Legacy item" || status != "completed" || position != 8 || !outdated || key.Valid || url != "" || group.Valid {
		t.Fatal("migration changed legacy data or invented import metadata")
	}
	var count int
	if err = db.QueryRow("SELECT count(*) FROM admin_sessions WHERE token_hash='fictional-session' AND expires_at=12345").Scan(&count); err != nil || count != 1 {
		t.Fatalf("session was changed: %v", err)
	}
	if err = db.QueryRow("SELECT count(*) FROM course_editions WHERE id=1 AND course_name='Legacy course' AND edition_label='Test' AND source_url='https://example.com/legacy'").Scan(&count); err != nil || count != 1 {
		t.Fatalf("course was changed: %v", err)
	}
	if _, err = db.Exec(`INSERT INTO course_editions VALUES(2,'Second','Test','https://example.com/second');
 INSERT INTO course_groups VALUES(10,1,'labs','Labs'),(20,2,'labs','Labs');
 INSERT INTO learning_items(id,course_edition_id,kind,title,status,item_key,group_id)
 VALUES(8,1,'lab','Lab 1','not_started','lab-1',10),(9,2,'lab','Lab 1','not_started','lab-1',20);`); err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{
		"UPDATE learning_items SET item_key='lab-1' WHERE id=7",
		"UPDATE learning_items SET group_id=20 WHERE id=8",
		"UPDATE learning_items SET group_id=999 WHERE id=8",
		"UPDATE learning_items SET course_edition_id=999 WHERE id=7",
		"UPDATE learning_items SET kind='unknown' WHERE id=8",
		"UPDATE learning_items SET status='unknown' WHERE id=8",
		"UPDATE learning_items SET item_key=' ' WHERE id=8",
		"UPDATE learning_items SET position=-1 WHERE id=8",
		"UPDATE learning_items SET is_outdated=2 WHERE id=8",
		"INSERT INTO course_groups VALUES(11,1,'labs','Duplicate')",
		"DELETE FROM course_groups WHERE id=10",
	} {
		if _, err = db.Exec(query); err == nil {
			t.Fatalf("constraint accepted %s", query)
		}
	}
	if err = db.QueryRow("SELECT count(*) FROM pragma_foreign_key_check").Scan(&count); err != nil || count != 0 {
		t.Fatalf("foreign key check failed: %v", err)
	}
	// 迁移后的表可直接使用正式导入流程；旧 NULL key 仍明确拒绝，不自动配对。
	app := &application{db: db}
	course := courseImportFixture()
	requireImportResult(t, app, course, CourseImportCreated)
	requireImportResult(t, app, course, CourseImportUnchanged)
	course.SourceURL = "https://example.com/legacy"
	if _, err = app.storeCourse(course); err == nil || !strings.Contains(err.Error(), "without a stable key") {
		t.Fatalf("legacy key guard: %v", err)
	}
}

func TestCourseImportMigrationCLIRollsBackAndRejectsRepeat(t *testing.T) {
	cli, err := exec.LookPath("sqlite3")
	if err != nil {
		t.Skip("sqlite3 CLI is not installed")
	}
	script, err := os.ReadFile("migrations/004_add_course_import_structure.sql")
	if err != nil {
		t.Fatal(err)
	}
	db, path := legacyImportDatabase(t)
	run := func(input string) error {
		cmd := exec.Command(cli, "-bail", path)
		cmd.Stdin = strings.NewReader(input)
		return cmd.Run()
	}
	// 模拟换表后、提交前的失败，CLI 退出后必须恢复整个旧结构和数据。
	failing := strings.Replace(string(script), "COMMIT;", "INSERT INTO missing_table VALUES(1);\nCOMMIT;", 1)
	if err = run(failing); err == nil {
		t.Fatal("expected injected failure")
	}
	var count int
	if err = db.QueryRow("SELECT count(*) FROM sqlite_schema WHERE name IN ('course_groups','learning_items_new')").Scan(&count); err != nil || count != 0 {
		t.Fatalf("partial migration remained: %v", err)
	}
	if err = db.QueryRow("SELECT count(*) FROM learning_items WHERE id=7 AND status='completed' AND position=8 AND is_outdated=1").Scan(&count); err != nil || count != 1 {
		t.Fatalf("legacy row lost: %v", err)
	}
	if err = run(string(script)); err != nil {
		t.Fatal(err)
	}
	if err = run(string(script)); err == nil {
		t.Fatal("repeat migration should fail")
	}
	if err = db.QueryRow("SELECT count(*) FROM learning_items WHERE id=7 AND item_key IS NULL AND status='completed'").Scan(&count); err != nil || count != 1 {
		t.Fatalf("repeat changed data: %v", err)
	}
}
