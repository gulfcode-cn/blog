package main

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestUpdateCourseItemStatusHandler(t *testing.T) {
	for _, tc := range []struct {
		name, id, body, response string
		code                     int
		closed                   bool
	}{
		{"completed", "1", `{"status":"completed"}`, `{"status":"completed"}`, 200, false},
		{"in_progress", "1", `{"status":"in_progress"}`, `{"status":"in_progress"}`, 200, false},
		{"not_started", "1", `{"status":"not_started"}`, `{"status":"not_started"}`, 200, false},
		{"invalid_id", "abc", `{"status":"completed"}`, `{"error":"invalid_item_id"}`, 400, false},
		{"zero_id", "0", `{"status":"completed"}`, `{"error":"invalid_item_id"}`, 400, false},
		{"negative_id", "-1", `{"status":"completed"}`, `{"error":"invalid_item_id"}`, 400, false},
		{"invalid_status", "1", `{"status":"done"}`, `{"error":"invalid_status"}`, 400, false},
		{"missing_status", "1", `{}`, `{"error":"invalid_status"}`, 400, false},
		{"bad_json", "1", `{`, `{"error":"invalid_json"}`, 400, false},
		{"empty_body", "1", ``, `{"error":"invalid_json"}`, 400, false},
		{"unknown_field", "1", `{"stats":"completed"}`, `{"error":"invalid_json"}`, 400, false},
		{"wrong_type", "1", `{"status":123}`, `{"error":"invalid_json"}`, 400, false},
		{"extra_json", "1", `{"status":"completed"}{}`, `{"error":"invalid_json"}`, 400, false},
		{"missing_item", "999", `{"status":"completed"}`, `{"error":"learning_item_not_found"}`, 404, false},
		{"database_failure", "1", `{"status":"completed"}`, `{"error":"internal_error"}`, 500, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := testApplication(t)
			before, err := app.readCourseItems(1)
			if err != nil {
				t.Fatal(err)
			}
			if tc.closed {
				if err := app.db.Close(); err != nil {
					t.Fatal(err)
				}
			}
			// 单独验证业务 handler；实际路由上的权限检查由路由集成测试覆盖。
			mux := http.NewServeMux()
			mux.HandleFunc("PATCH /api/learning-items/{id}/status", app.handleUpdateCourseItemStatus)
			for range 2 {
				r := httptest.NewRequest("PATCH", "/api/learning-items/"+tc.id+"/status", strings.NewReader(tc.body))
				r.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()
				mux.ServeHTTP(w, r)
				if w.Code != tc.code || w.Body.String() != tc.response || w.Header().Get("Content-Type") != "application/json" {
					t.Fatalf("status=%d body=%s type=%s", w.Code, w.Body.String(), w.Header().Get("Content-Type"))
				}
			}
			if !tc.closed {
				want := append([]CourseItem(nil), before...)
				if tc.code == http.StatusOK {
					want[0].Status = tc.name
				}
				after, err := app.readCourseItems(1)
				if err != nil || !reflect.DeepEqual(after, want) {
					t.Fatalf("unexpected data after requests: %+v; err=%v", after, err)
				}
			}
		})
	}
}

func TestStatusWriteRouteRequiresAdmin(t *testing.T) {
	app := testApplication(t)
	w := httptest.NewRecorder()
	r := httptest.NewRequest("PATCH", "/api/learning-items/1/status", strings.NewReader(`{"status":"completed"}`))
	app.routes().ServeHTTP(w, r)
	if w.Code != http.StatusUnauthorized || w.Body.String() != `{"error":"unauthorized"}` {
		t.Fatalf("unauthenticated write: status=%d body=%s", w.Code, w.Body.String())
	}
	items, err := app.readCourseItems(1)
	if err != nil || len(items) != 3 || items[0].Status != "not_started" {
		t.Fatalf("unauthenticated request changed data: %+v; err=%v", items, err)
	}
}
