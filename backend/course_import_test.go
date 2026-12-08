package main

import (
	"bytes"
	"database/sql"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
)

func courseImportFixture() CourseImport {
	return CourseImport{
		FormatVersion: 1, CourseName: "Example CS", EditionLabel: "Example edition",
		SourceURL: "https://example.org/course/?term=one%2Ftwo&b=2&a=1#schedule",
		Groups:    []CourseImportGroup{{Key: "project-1", Title: "Project 1"}},
		Items: []CourseImportItem{
			{Key: "lecture-1", Kind: "lecture", Title: "Lecture 1", SourceURL: "https://example.org/lecture/1"},
			{Key: "lab-1", Kind: "lab", Title: "Lab 1", SourceURL: "http://example.org/lab/1"},
			{Key: "project-1", Kind: "project", Title: "Project 1", SourceURL: "https://example.org/project/1", GroupKey: "project-1"},
		},
		ReviewNotes: []string{},
	}
}

func marshalCourseImport(t *testing.T, value any) []byte {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestCourseImportJSONShape(t *testing.T) {
	data := marshalCourseImport(t, courseImportFixture())
	if _, err := decodeCourseImport(data); err != nil {
		t.Fatal(err)
	}
	for _, scope := range []struct {
		name   string
		fields []string
	}{
		{"root", []string{"format_version", "course_name", "edition_label", "source_url", "groups", "items", "review_notes"}},
		{"groups", []string{"key", "title"}},
		{"items", []string{"key", "kind", "title", "source_url", "group_key"}},
	} {
		for _, field := range scope.fields {
			for _, null := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%s/null=%t", scope.name, field, null), func(t *testing.T) {
					var root map[string]any
					if err := json.Unmarshal(data, &root); err != nil {
						t.Fatal(err)
					}
					object, path := root, field
					if scope.name != "root" {
						object = root[scope.name].([]any)[0].(map[string]any)
						path = scope.name + "[0]." + field
					}
					if null {
						object[field] = nil
					} else {
						delete(object, field)
					}
					_, err := decodeCourseImport(marshalCourseImport(t, root))
					var invalid *courseImportValidationError
					if !errors.As(err, &invalid) || invalid.Field != path || !errors.Is(err, errInvalidCourseImport) {
						t.Fatalf("expected field %s, got %v", path, err)
					}
				})
			}
		}
	}
	for _, text := range []string{
		`null`, `[]`, `1`, `{}`, `{"format_version":1,`,
		string(data) + `{}`, "\xef\xbb\xbf" + string(data),
		strings.Replace(string(data), `"format_version":1`, `"format_version":"1"`, 1),
		strings.Replace(string(data), `"format_version":1`, `"format_version":1,"format_version":1`, 1),
		strings.Replace(string(data), `"title":"Lecture 1"`, `"title":"Lecture 1","title":"Lecture 2"`, 1),
		strings.Replace(string(data), `"course_name":"Example CS"`, `"course_name":"`+string([]byte{0xff})+`"`, 1),
		strings.Replace(string(data), `"groups":[`, `"groups":[null,`, 1),
		strings.Replace(string(data), `"items":[`, `"items":[null,`, 1),
		strings.Replace(string(data), `"review_notes":[]`, `"review_notes":[null]`, 1),
		strings.Replace(string(data), `"review_notes":[]`, `"review_notes":[12]`, 1),
		strings.Replace(string(data), `"key":"lecture-1"`, `"key":"lecture-1","status":"completed"`, 1),
		strings.Replace(string(data), `"key":"project-1"`, `"key":"project-1","id":12`, 1),
		strings.Replace(string(data), `"format_version":1`, `"FormatVersion":1`, 1),
	} {
		if _, err := decodeCourseImport([]byte(text)); err == nil {
			t.Errorf("unexpectedly accepted JSON: %.120s", text)
		}
	}
}

func TestCourseImportValidation(t *testing.T) {
	for _, tc := range []struct {
		name, field string
		change      func(*CourseImport)
	}{
		{"version", "format_version", func(c *CourseImport) { c.FormatVersion = 2 }},
		{"course_name", "course_name", func(c *CourseImport) { c.CourseName = " \t\n" }},
		{"edition", "edition_label", func(c *CourseImport) { c.EditionLabel = " " }},
		{"course_url", "source_url", func(c *CourseImport) { c.SourceURL = "" }},
		{"group_title", "groups[0].title", func(c *CourseImport) { c.Groups[0].Title = " " }},
		{"group_key", "groups[0].key", func(c *CourseImport) { c.Groups[0].Key = "Project-1" }},
		{"duplicate_groups", "groups[1].key", func(c *CourseImport) { c.Groups = append(c.Groups, c.Groups[0]) }},
		{"item_title", "items[0].title", func(c *CourseImport) { c.Items[0].Title = " " }},
		{"item_key", "items[0].key", func(c *CourseImport) { c.Items[0].Key = "lecture--1" }},
		{"duplicate_items", "items[1].key", func(c *CourseImport) { c.Items[1].Key = " lecture-1 " }},
		{"kind", "items[0].kind", func(c *CourseImport) { c.Items[0].Kind = "video" }},
		{"item_url", "items[0].source_url", func(c *CourseImport) { c.Items[0].SourceURL = "/relative" }},
		{"unknown_group", "items[0].group_key", func(c *CourseImport) { c.Items[0].GroupKey = "missing" }},
		{"empty_group", "groups[0].key", func(c *CourseImport) { c.Items[2].GroupKey = "" }},
		{"blank_note", "review_notes[0]", func(c *CourseImport) { c.ReviewNotes = []string{" \t"} }},
		{"missing_link_note", "items[0].source_url", func(c *CourseImport) { c.Items[0].SourceURL = "" }},
		{"note_without_explanation", "items[0].source_url", func(c *CourseImport) { c.Items[0].SourceURL = ""; c.ReviewNotes = []string{"[lecture-1] "} }},
		{"note_for_other_item", "items[0].source_url", func(c *CourseImport) {
			c.Items[0].SourceURL = ""
			c.ReviewNotes = []string{"[lecture-2] Link unavailable"}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			course := courseImportFixture()
			tc.change(&course)
			normalizeCourseImport(&course)
			var invalid *courseImportValidationError
			if err := validateCourseImport(course); !errors.As(err, &invalid) || invalid.Field != tc.field {
				t.Fatalf("expected %s, got %v", tc.field, err)
			}
		})
	}
	for _, n := range []int{0, 1, 999, 1000, 1001} {
		t.Run(fmt.Sprintf("count_%d", n), func(t *testing.T) {
			course := courseImportFixture()
			course.Groups = []CourseImportGroup{}
			course.Items = nil
			for i := 0; i < n; i++ {
				course.Items = append(course.Items, CourseImportItem{Key: fmt.Sprintf("lecture-%d", i), Kind: "lecture", Title: "Example", SourceURL: "https://example.org/shared"})
			}
			if err := validateCourseImport(course); (err != nil) != (n == 0 || n > 1000) {
				t.Fatalf("n=%d err=%v", n, err)
			}
		})
	}
	for _, key := range []string{"", "A", "-key", "key-", "key--1", "key_1", "课", "two words"} {
		course := courseImportFixture()
		course.Items[0].Key = key
		if err := validateCourseImport(course); err == nil {
			t.Errorf("accepted invalid key %q", key)
		}
	}
	for _, kind := range []string{"lecture", "lab", "homework", "project"} {
		course := courseImportFixture()
		course.Items[0].Kind = kind
		course.Items[0].SourceURL = ""
		course.ReviewNotes = []string{"[lecture-1] Public resource not available"}
		if err := validateCourseImport(course); err != nil {
			t.Fatalf("kind=%s: %v", kind, err)
		}
	}
}

func TestCourseImportURLs(t *testing.T) {
	for _, value := range []string{"https://example.org/a?x=1#part", "http://example.org:8080/", "https://[::1]/", "https://example.org/a%20b"} {
		if err := validateCourseURL(value, "source_url", false); err != nil {
			t.Errorf("%s: %v", value, err)
		}
	}
	for _, value := range []string{"", "hello", "/relative", "//example.org/a", "file:///tmp/a", "javascript:alert(1)", "data:text/plain,a", "https://", "https://:80/a", "https://user:pass@example.org", "https://@example.org", "https://example.org/%zz", "https://example.org/a b", "https://example.org:bad/"} {
		if err := validateCourseURL(value, "source_url", false); err == nil {
			t.Errorf("accepted %q", value)
		}
	}
	if err := validateCourseURL("", "items[0].source_url", true); err != nil {
		t.Fatal(err)
	}
}

func TestCourseImportNormalizationAndDocuments(t *testing.T) {
	want := courseImportFixture()
	course := courseImportFixture()
	course.CourseName = " \t" + course.CourseName + "\n"
	course.EditionLabel = " " + course.EditionLabel + " "
	course.SourceURL = " " + course.SourceURL + " "
	course.Groups[0].Key = " project-1 "
	course.Groups[0].Title = " Project 1 "
	for i := range course.Items {
		item := &course.Items[i]
		item.Key = " " + item.Key + " "
		item.Kind = " " + item.Kind + " "
		item.Title = " " + item.Title + " "
		item.SourceURL = " " + item.SourceURL + " "
		item.GroupKey = " " + item.GroupKey + " "
	}
	normalizeCourseImport(&course)
	if !reflect.DeepEqual(course, want) {
		t.Fatalf("normalization changed identity/order or missed whitespace: %+v", course)
	}
	for _, path := range []string{"../docs/examples/course-plan-v1.example.json", "../docs/courses/cs168-spring-2025.json"} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		course, err := decodeCourseImport(data)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		normalizeCourseImport(&course)
		if err := validateCourseImport(course); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
	}
}

func importTableCounts(t *testing.T, app *application) [3]int {
	t.Helper()
	var counts [3]int
	for i, table := range []string{"course_editions", "course_groups", "learning_items"} {
		if err := app.db.QueryRow("SELECT count(*) FROM " + table).Scan(&counts[i]); err != nil {
			t.Fatal(err)
		}
	}
	return counts
}

func TestCourseImportRouteAndPersistence(t *testing.T) {
	app := testApplication(t)
	token, err := app.createAdminSession()
	if err != nil {
		t.Fatal(err)
	}
	mux := app.routes()
	post := func(data []byte, authenticated bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/api/course-imports", bytes.NewReader(data))
		r.ContentLength = -1 // 模拟没有 Content-Length 的流式正文。
		r.Header.Set("Content-Type", "application/json")
		if authenticated {
			r.AddCookie(&http.Cookie{Name: "admin_session", Value: token})
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	before := importTableCounts(t, app)
	if w := post(marshalCourseImport(t, courseImportFixture()), false); w.Code != 401 {
		t.Fatalf("anonymous status=%d", w.Code)
	}
	for _, tc := range []struct{ body, code string }{
		{`{`, "invalid_json"}, {`{}`, "invalid_course_import"},
	} {
		w := post([]byte(tc.body), true)
		if w.Code != 400 || !strings.Contains(w.Body.String(), tc.code) {
			t.Fatalf("invalid request: %d %s", w.Code, w.Body.String())
		}
	}
	invalid := courseImportFixture()
	invalid.Items[0].Kind = "video"
	w := post(marshalCourseImport(t, invalid), true)
	var response map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if w.Code != 400 || response["field"] != "items[0].kind" || response["message"] == "" {
		t.Fatalf("missing useful validation error: %d %s", w.Code, w.Body.String())
	}
	invalid = courseImportFixture()
	invalid.Items[0].GroupKey = "missing"
	if w := post(marshalCourseImport(t, invalid), true); w.Code != 400 || !strings.Contains(w.Body.String(), "items[0].group_key") {
		t.Fatalf("unknown group: %d %s", w.Code, w.Body.String())
	}
	valid := marshalCourseImport(t, courseImportFixture())
	// 不依赖 Content-Length；多出的一个字节也必须被拒绝。
	oversize := append(bytes.Repeat([]byte(" "), maxCourseImportBytes-len(valid)+1), valid...)
	if w := post(oversize, true); w.Code != 413 || !strings.Contains(w.Body.String(), "course_import_too_large") {
		t.Fatalf("oversize status=%d body=%s", w.Code, w.Body.String())
	}
	if after := importTableCounts(t, app); after != before {
		t.Fatalf("invalid requests wrote data: %v -> %v", before, after)
	}
	course := courseImportFixture()
	course.CourseName = " Example CS "
	course.Items[0].Title = " Lecture 1 "
	course.SourceURL = " " + course.SourceURL + " "
	data := marshalCourseImport(t, course)
	data = append(data, bytes.Repeat([]byte(" "), maxCourseImportBytes-len(data))...)
	w = post(data, true)
	if w.Code != 200 || w.Body.String() != `{"import":"created"}` {
		t.Fatalf("exact-limit import: %d %s", w.Code, w.Body.String())
	}
	var id int
	var name string
	if err := app.db.QueryRow("SELECT id,course_name FROM course_editions WHERE source_url=?", strings.TrimSpace(course.SourceURL)).Scan(&id, &name); err != nil {
		t.Fatal(err)
	}
	if name != "Example CS" {
		t.Fatal("saved unnormalized course name")
	}
	items, err := app.readCourseItems(id)
	if err != nil || len(items) != 3 {
		t.Fatalf("readback: %+v %v", items, err)
	}
	for i, item := range items {
		if item.Position != i || item.Status != "not_started" || item.Title != strings.TrimSpace(course.Items[i].Title) {
			t.Fatalf("incorrect saved item: %+v", item)
		}
		var group sql.NullInt64
		if err := app.db.QueryRow("SELECT group_id FROM learning_items WHERE id=?", item.ID).Scan(&group); err != nil {
			t.Fatal(err)
		}
		if group.Valid != (i == 2) {
			t.Fatalf("unexpected group: %v", group)
		}
	}
	public := getResponse(t, app, fmt.Sprintf("/api/course-editions/%d/items", id), 200)
	var publicItems []CourseItem
	if err := json.Unmarshal(public.Body.Bytes(), &publicItems); err != nil || len(publicItems) != len(course.Items) {
		t.Fatalf("public GET missed imported items: %s, err=%v", public.Body.String(), err)
	}
	for i, item := range publicItems {
		if item.Title != strings.TrimSpace(course.Items[i].Title) || item.SourceURL != course.Items[i].SourceURL {
			t.Fatalf("public item %d has wrong title or resource URL: %+v", i, item)
		}
	}
	beforeRepeat := importTableCounts(t, app)
	if w := post(marshalCourseImport(t, course), true); w.Code != 200 || w.Body.String() != `{"import":"unchanged"}` {
		t.Fatalf("identical import: %d %s", w.Code, w.Body.String())
	}
	course.CourseName = "Updated Example CS"
	if w := post(marshalCourseImport(t, course), true); w.Code != 200 || w.Body.String() != `{"import":"updated"}` {
		t.Fatalf("updated import: %d %s", w.Code, w.Body.String())
	}
	if after := importTableCounts(t, app); after != beforeRepeat {
		t.Fatalf("reimport added duplicate records: %v -> %v", beforeRepeat, after)
	}
	if err := app.db.QueryRow("SELECT course_name FROM course_editions WHERE id=?", id).Scan(&name); err != nil || name != course.CourseName {
		t.Fatalf("updated name was not saved: name=%q err=%v", name, err)
	}
	var sequence int
	var databaseName, path string
	if err := app.db.QueryRow("PRAGMA database_list").Scan(&sequence, &databaseName, &path); err != nil {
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
	var count int
	if err := reopened.QueryRow("SELECT count(*) FROM learning_items WHERE course_edition_id=?", id).Scan(&count); err != nil || count != 3 {
		t.Fatalf("import did not persist after reopening: count=%d err=%v", count, err)
	}
}

func TestCourseImportRollbackAndDatabaseErrors(t *testing.T) {
	for _, failure := range []string{"unknown_group", "sql_error"} {
		t.Run(failure, func(t *testing.T) {
			app := testApplication(t)
			course := courseImportFixture()
			before := importTableCounts(t, app)
			switch failure {
			case "unknown_group":
				course.Items[2].GroupKey = "missing"
			case "sql_error":
				// 在保存第三项时模拟数据库故障；验证之前的课程、组和条目全部回滚。
				if _, err := app.db.Exec(`CREATE TRIGGER fail_import BEFORE INSERT ON learning_items WHEN NEW.item_key='project-1' BEGIN SELECT RAISE(ABORT, 'test-only storage failure'); END;`); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := app.storeCourse(course); err == nil {
				t.Fatal("expected failure")
			} else if failure == "unknown_group" && !errors.Is(err, errInvalidCourseImport) {
				t.Fatalf("lost validation error category: %v", err)
			}
			if after := importTableCounts(t, app); after != before {
				t.Fatalf("partial write: %v -> %v", before, after)
			}
			if failure == "sql_error" {
				w := httptest.NewRecorder()
				app.handleStoreImportCourse(w, httptest.NewRequest(http.MethodPost, "/api/course-imports", bytes.NewReader(marshalCourseImport(t, course))))
				if w.Code != 500 || w.Body.String() != `{"error":"internal_error"}` {
					t.Fatalf("database details leaked: %d %s", w.Code, w.Body.String())
				}
			}
		})
	}
}
