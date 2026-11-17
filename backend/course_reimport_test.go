package main

import (
	"database/sql"
	"reflect"
	"strings"
	"testing"
)

// 快照同时检查内容、数据库身份和学习状态，避免只检查返回结果而漏掉误写。
type importedGroupSnapshot struct {
	ID    int
	Title string
}

type importedItemSnapshot struct {
	ID, Position             int
	Kind, Title, URL, Status string
	GroupID                  sql.NullInt64
	IsOutdated               bool
}

type importedCourseSnapshot struct {
	ID          int
	Name, Label string
	Groups      map[string]importedGroupSnapshot
	Items       map[string]importedItemSnapshot
}

func readImportSnapshot(t *testing.T, app *application, sourceURL string) importedCourseSnapshot {
	t.Helper()
	s := importedCourseSnapshot{
		Groups: make(map[string]importedGroupSnapshot),
		Items:  make(map[string]importedItemSnapshot),
	}
	if err := app.db.QueryRow("SELECT id,course_name,edition_label FROM course_editions WHERE source_url=?", sourceURL).Scan(&s.ID, &s.Name, &s.Label); err != nil {
		t.Fatal(err)
	}
	groups, err := app.db.Query("SELECT group_key,id,title FROM course_groups WHERE course_edition_id=?", s.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer groups.Close()
	for groups.Next() {
		var key string
		var group importedGroupSnapshot
		if err := groups.Scan(&key, &group.ID, &group.Title); err != nil {
			t.Fatal(err)
		}
		s.Groups[key] = group
	}
	if err := groups.Err(); err != nil {
		t.Fatal(err)
	}
	if err := groups.Close(); err != nil {
		t.Fatal(err)
	}
	items, err := app.db.Query("SELECT item_key,id,position,kind,title,source_url,status,group_id,is_outdated FROM learning_items WHERE course_edition_id=?", s.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer items.Close()
	for items.Next() {
		var key string
		var item importedItemSnapshot
		if err := items.Scan(&key, &item.ID, &item.Position, &item.Kind, &item.Title, &item.URL, &item.Status, &item.GroupID, &item.IsOutdated); err != nil {
			t.Fatal(err)
		}
		s.Items[key] = item
	}
	if err := items.Err(); err != nil {
		t.Fatal(err)
	}
	return s
}

func requireImportResult(t *testing.T, app *application, course CourseImport, want CourseImportResult) {
	t.Helper()
	// 正常路径沿用 handler 的前置校验；故障注入测试另行直接调用存储函数。
	if err := validateCourseImport(course); err != nil {
		t.Fatal(err)
	}
	if result, err := app.storeCourse(course); err != nil || result != want {
		t.Fatalf("import result=%q err=%v, want %q", result, err, want)
	}
}

func TestCourseReimportUpdatesContentAndOrderWithoutResettingProgress(t *testing.T) {
	app := testApplication(t)
	course := courseImportFixture()
	requireImportResult(t, app, course, CourseImportCreated)
	before := readImportSnapshot(t, app, course.SourceURL)
	if err := app.updateCourseItemStatus(before.Items["lecture-1"].ID, "completed"); err != nil {
		t.Fatal(err)
	}
	before = readImportSnapshot(t, app, course.SourceURL)
	requireImportResult(t, app, course, CourseImportUnchanged)
	if after := readImportSnapshot(t, app, course.SourceURL); !reflect.DeepEqual(before, after) {
		t.Fatal("identical import changed stored records")
	}

	course.CourseName = "Revised CS"
	course.EditionLabel = "Revised label"
	course.Groups[0].Title = "Revised project group"
	course.Items[0].Title = "Revised lecture"
	course.Items[0].SourceURL = "https://example.org/revised"
	course.Items[0], course.Items[1] = course.Items[1], course.Items[0]
	requireImportResult(t, app, course, CourseImportUpdated)
	after := readImportSnapshot(t, app, course.SourceURL)
	if after.ID != before.ID || after.Name != course.CourseName || after.Label != course.EditionLabel {
		t.Fatalf("incorrect course update: %+v", after)
	}
	if after.Groups["project-1"].ID != before.Groups["project-1"].ID || after.Groups["project-1"].Title != course.Groups[0].Title {
		t.Fatal("group identity or title is incorrect")
	}
	for position, item := range course.Items {
		old, saved := before.Items[item.Key], after.Items[item.Key]
		if saved.ID != old.ID || saved.Status != old.Status || saved.Position != position || saved.Title != item.Title || saved.URL != item.SourceURL {
			t.Fatalf("incorrect update for %s: %+v", item.Key, saved)
		}
	}
	public, err := app.readCourseItems(after.ID)
	if err != nil || len(public) != 3 || public[0].ID != before.Items["lab-1"].ID {
		t.Fatalf("public readback order: %+v err=%v", public, err)
	}
	requireImportResult(t, app, course, CourseImportUnchanged)
}

func TestCourseReimportAddsGroupedAndUngroupedItemsInOrder(t *testing.T) {
	app := testApplication(t)
	course := courseImportFixture()
	requireImportResult(t, app, course, CourseImportCreated)
	before := readImportSnapshot(t, app, course.SourceURL)
	course.Groups = append(course.Groups, CourseImportGroup{Key: "project-2", Title: "Project 2"})
	course.Items = []CourseImportItem{
		course.Items[0],
		{Key: "lecture-new", Kind: "lecture", Title: "New lecture", SourceURL: "https://example.org/new"},
		course.Items[1], course.Items[2],
		{Key: "project-2", Kind: "project", Title: "Project 2", SourceURL: "https://example.org/project/2", GroupKey: "project-2"},
	}
	requireImportResult(t, app, course, CourseImportUpdated)
	after := readImportSnapshot(t, app, course.SourceURL)
	if len(after.Items) != 5 || len(after.Groups) != 2 {
		t.Fatalf("incorrect record counts: %+v", after)
	}
	for position, item := range course.Items {
		saved := after.Items[item.Key]
		if saved.Position != position || saved.Status != "not_started" {
			t.Fatalf("incorrect position/status for %s: %+v", item.Key, saved)
		}
		if old, ok := before.Items[item.Key]; ok && saved.ID != old.ID {
			t.Fatalf("existing item %s received a new ID", item.Key)
		}
	}
	if after.Items["lecture-new"].GroupID.Valid || after.Items["project-2"].GroupID != (sql.NullInt64{Int64: int64(after.Groups["project-2"].ID), Valid: true}) {
		t.Fatal("new item groups were not preserved")
	}
	requireImportResult(t, app, course, CourseImportUnchanged)
}

func TestCourseReimportIsolatesOtherCourses(t *testing.T) {
	app := testApplication(t)
	course, other := courseImportFixture(), courseImportFixture()
	other.SourceURL = "https://example.org/another-edition"
	requireImportResult(t, app, course, CourseImportCreated)
	requireImportResult(t, app, other, CourseImportCreated)
	before := readImportSnapshot(t, app, other.SourceURL)
	course.Groups[0].Title = "Changed group"
	course.Items[0].Title = "Changed ungrouped lecture"
	course.Items[2].Title = "Changed grouped project"
	requireImportResult(t, app, course, CourseImportUpdated)
	if after := readImportSnapshot(t, app, other.SourceURL); !reflect.DeepEqual(before, after) {
		t.Fatalf("reimport changed another course: before=%+v after=%+v", before, after)
	}
}

func TestCourseReimportRegroupsAndRetainsMissingRecords(t *testing.T) {
	app := testApplication(t)
	course := courseImportFixture()
	requireImportResult(t, app, course, CourseImportCreated)
	before := readImportSnapshot(t, app, course.SourceURL)
	if err := app.updateCourseItemStatus(before.Items["lecture-1"].ID, "completed"); err != nil {
		t.Fatal(err)
	}
	before = readImportSnapshot(t, app, course.SourceURL)
	course.Groups = []CourseImportGroup{{Key: "lab-group", Title: "Lab group"}}
	course.Items = course.Items[1:]
	course.Items[0].GroupKey = "lab-group"
	course.Items[1].GroupKey = ""
	requireImportResult(t, app, course, CourseImportUpdated)
	after := readImportSnapshot(t, app, course.SourceURL)
	// 缺失项只验证身份/进度保留；其末尾排列策略尚未确定，不锁定旧 position。
	retained, old := after.Items["lecture-1"], before.Items["lecture-1"]
	if retained.ID != old.ID || retained.Status != old.Status || retained.Title != old.Title {
		t.Fatal("missing item was deleted or its progress was reset")
	}
	if after.Groups["project-1"] != before.Groups["project-1"] {
		t.Fatal("missing group was deleted or replaced")
	}
	if after.Items["project-1"].GroupID.Valid || after.Items["lab-1"].GroupID != (sql.NullInt64{Int64: int64(after.Groups["lab-group"].ID), Valid: true}) {
		t.Fatal("moving items into/out of groups failed")
	}
	requireImportResult(t, app, course, CourseImportUnchanged)
}

func TestCourseReimportRollsBackAllChangesOnFailure(t *testing.T) {
	for _, failure := range []string{"sql_error", "update_error", "missing_group"} {
		t.Run(failure, func(t *testing.T) {
			app := testApplication(t)
			course := courseImportFixture()
			requireImportResult(t, app, course, CourseImportCreated)
			before := readImportSnapshot(t, app, course.SourceURL)
			course.CourseName = "Must roll back"
			course.Groups[0].Title = "Must roll back"
			course.Items[0].Title = "Must roll back"
			course.Items = append(course.Items, CourseImportItem{Key: "lecture-new", Kind: "lecture", Title: "New", SourceURL: "https://example.org/new"})
			if failure == "sql_error" {
				if _, err := app.db.Exec(`CREATE TRIGGER fail_reimport BEFORE INSERT ON learning_items WHEN NEW.item_key='lecture-new' BEGIN SELECT RAISE(ABORT, 'test-only failure'); END;`); err != nil {
					t.Fatal(err)
				}
			} else if failure == "update_error" {
				// 第二项更新失败，必须同时撤销此前的课程、分组和第一项更新。
				course.Items[1].Title = "Must roll back"
				if _, err := app.db.Exec(`CREATE TRIGGER fail_reimport_update BEFORE UPDATE ON learning_items WHEN NEW.item_key='lab-1' BEGIN SELECT RAISE(ABORT, 'test-only update failure'); END;`); err != nil {
					t.Fatal(err)
				}
			} else {
				// 故意绕过 handler 校验，验证存储防御分支不会返回 nil 错误。
				course.Items[3].GroupKey = "missing"
			}
			if _, err := app.storeCourse(course); err == nil {
				t.Fatal("expected import failure")
			}
			if after := readImportSnapshot(t, app, course.SourceURL); !reflect.DeepEqual(before, after) {
				t.Fatalf("partial changes escaped rollback: before=%+v after=%+v", before, after)
			}
		})
	}
}

func TestCourseReimportRejectsLegacyNullKeyAndRollsBack(t *testing.T) {
	app := testApplication(t)
	course := courseImportFixture()
	requireImportResult(t, app, course, CourseImportCreated)
	before := readImportSnapshot(t, app, course.SourceURL)
	legacyItem := before.Items["lecture-1"]
	if _, err := app.db.Exec("UPDATE learning_items SET item_key=NULL, status='completed' WHERE id=?", legacyItem.ID); err != nil {
		t.Fatal(err)
	}
	counts := importTableCounts(t, app)
	// 元数据和分组先更新，随后读取到旧 NULL key；失败必须撤销先前的更新。
	course.CourseName = "Must roll back"
	course.Groups[0].Title = "Must roll back"
	if _, err := app.storeCourse(course); err == nil || !strings.Contains(err.Error(), "migrate legacy records before reimporting") {
		t.Fatalf("expected legacy migration error, got %v", err)
	}
	var name, groupTitle, itemTitle, status string
	var key sql.NullString
	if err := app.db.QueryRow(`
		SELECT c.course_name, g.title, i.title, i.status, i.item_key
		FROM course_editions c
		JOIN course_groups g ON g.course_edition_id=c.id
		JOIN learning_items i ON i.course_edition_id=c.id
		WHERE c.id=? AND g.id=? AND i.id=?
	`, before.ID, before.Groups["project-1"].ID, legacyItem.ID).Scan(&name, &groupTitle, &itemTitle, &status, &key); err != nil {
		t.Fatal(err)
	}
	if name != before.Name || groupTitle != before.Groups["project-1"].Title || itemTitle != legacyItem.Title || status != "completed" || key.Valid {
		t.Fatalf("legacy import changed stored data: name=%q group=%q item=%q status=%q key=%+v", name, groupTitle, itemTitle, status, key)
	}
	if after := importTableCounts(t, app); after != counts {
		t.Fatalf("legacy import changed row counts: before=%v after=%v", counts, after)
	}
}
