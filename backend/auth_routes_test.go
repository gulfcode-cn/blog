package main

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"golang.org/x/crypto/argon2"
)

func TestLoginCookieAuthorizesStatusUpdate(t *testing.T) {
	app := testApplication(t)
	app.adminPassword = passwordRecord{Salt: []byte("0123456789abcdef"), Time: 2, Memory: 19 * 1024, Threads: 1}
	app.adminPassword.Hash = argon2.IDKey([]byte("test-only-password"), app.adminPassword.Salt, 2, 19*1024, 1, 32)
	mux := app.routes()
	request := func(method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if body != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	before, err := app.readCourseItems(1)
	if err != nil {
		t.Fatal(err)
	}
	assertItems := func(want []CourseItem) {
		t.Helper()
		got, err := app.readCourseItems(1)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("unexpected items: %+v err=%v", got, err)
		}
	}
	// 读取始终公开；无 Cookie 时修改必须被拦截且不改变任何学习项。
	for _, path := range []string{"/api/course-editions", "/api/course-editions/1/items"} {
		if w := request(http.MethodGet, path, "", nil); w.Code != http.StatusOK {
			t.Fatalf("public GET %s: %d", path, w.Code)
		}
	}
	path := "/api/learning-items/1/status"
	if w := request(http.MethodPatch, path, `{"status":"completed"}`, nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous write: %d", w.Code)
	}
	assertItems(before)

	login := request(http.MethodPost, "/api/admin/login", `{"password":"test-only-password"}`, nil)
	response := login.Result()
	defer response.Body.Close()
	cookies := response.Cookies()
	if login.Code != http.StatusOK || login.Body.String() != `{"authenticated":true}` || len(cookies) != 1 {
		t.Fatal("login did not provide a session cookie")
	}
	cookie := cookies[0]
	// 使用真实登录响应中的 Cookie，验证中间件放行、路径 ID 提取和数据保存。
	for range 2 {
		if w := request(http.MethodPatch, path, `{"status":"completed"}`, cookie); w.Code != http.StatusOK || w.Body.String() != `{"status":"completed"}` {
			t.Fatalf("authorized write: status=%d body=%s", w.Code, w.Body.String())
		}
	}
	want := append([]CourseItem(nil), before...)
	want[0].Status = "completed"
	assertItems(want)
	w := request(http.MethodGet, "/api/course-editions/1/items", "", nil)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"status":"completed"`) {
		t.Fatal("public read did not return saved state")
	}
	if w := request(http.MethodPatch, path, `{"status":"invalid"}`, cookie); w.Code != http.StatusBadRequest {
		t.Fatalf("authorized invalid status: %d", w.Code)
	}
	assertItems(want)

	unknown := &http.Cookie{Name: "admin_session", Value: strings.Repeat("0", 64)}
	if w := request(http.MethodPatch, path, `{"status":"not_started"}`, unknown); w.Code != http.StatusUnauthorized {
		t.Fatalf("unknown session: %d", w.Code)
	}
	assertItems(want)
	if _, err := app.db.Exec("UPDATE admin_sessions SET expires_at=0"); err != nil {
		t.Fatal(err)
	}
	if w := request(http.MethodPatch, path, `{"status":"not_started"}`, cookie); w.Code != http.StatusUnauthorized {
		t.Fatalf("expired session: %d", w.Code)
	}
	assertItems(want)
	if err := app.db.Close(); err != nil {
		t.Fatal(err)
	}
	if w := request(http.MethodPatch, path, `{"status":"not_started"}`, cookie); w.Code != http.StatusInternalServerError || w.Body.String() != `{"error":"internal_error"}` {
		t.Fatal("session lookup failure was not returned as a generic 500")
	}
}

func TestRoutesRejectUnknownPathsAndWrongMethods(t *testing.T) {
	mux := testApplication(t).routes()
	for _, tc := range []struct {
		method, path, allow string
		status              int
	}{
		{http.MethodPost, "/api/not-exist", "", http.StatusNotFound},
		{http.MethodGet, "/api/admin/login", http.MethodPost, http.StatusMethodNotAllowed},
		{http.MethodPost, "/api/learning-items/1/status", http.MethodPatch, http.StatusMethodNotAllowed},
	} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != tc.status || w.Header().Get("Allow") != tc.allow {
			t.Errorf("%s %s: status=%d Allow=%q", tc.method, tc.path, w.Code, w.Header().Get("Allow"))
		}
	}
}
