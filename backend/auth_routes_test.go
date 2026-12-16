package main

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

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
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s %s: missing no-store", method, path)
		}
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

	if w := request(http.MethodGet, "/api/admin/session", "", nil); w.Code != http.StatusOK || w.Body.String() != `{"authenticated":false}` {
		t.Fatal("visitor session status should be false with HTTP 200")
	}
	login := request(http.MethodPost, "/api/admin/login", `{"password":"test-only-password"}`, nil)
	response := login.Result()
	defer response.Body.Close()
	cookies := response.Cookies()
	if login.Code != http.StatusOK || login.Body.String() != `{"authenticated":true}` || len(cookies) != 1 {
		t.Fatal("login did not provide a session cookie")
	}
	cookie := cookies[0]
	if w := request(http.MethodGet, "/api/admin/session", "", cookie); w.Code != http.StatusOK || w.Body.String() != `{"authenticated":true}` {
		t.Fatal("login cookie did not produce authenticated session status")
	}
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
	if w := request(http.MethodGet, "/api/admin/session", "", cookie); w.Code != http.StatusOK || w.Body.String() != `{"authenticated":false}` {
		t.Fatal("expired session status should be false with HTTP 200")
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
		{http.MethodGet, "/api/admin/logout", http.MethodPost, http.StatusMethodNotAllowed},
		{http.MethodPost, "/api/admin/session", "GET, HEAD", http.StatusMethodNotAllowed},
		{http.MethodPost, "/api/friends", "GET, HEAD", http.StatusMethodNotAllowed},
		{http.MethodPost, "/api/learning-items/1/status", http.MethodPatch, http.StatusMethodNotAllowed},
	} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != tc.status || w.Header().Get("Allow") != tc.allow {
			t.Errorf("%s %s: status=%d Allow=%q", tc.method, tc.path, w.Code, w.Header().Get("Allow"))
		}
	}
}

func TestAdminLogoutRoute(t *testing.T) {
	known := strings.Repeat("1", 64)
	other := strings.Repeat("2", 64)
	sum := sha256.Sum256([]byte(known))
	knownHash := hex.EncodeToString(sum[:])
	sum = sha256.Sum256([]byte(other))
	otherHash := hex.EncodeToString(sum[:])
	for _, tc := range []struct {
		name, token                          string
		cookie, expired, repeat, wantDeleted bool
		closed, rejectDelete                 bool
		status                               int
	}{
		{name: "valid", token: known, cookie: true, wantDeleted: true, status: 200},
		{name: "expired", token: known, cookie: true, expired: true, wantDeleted: true, status: 200},
		{name: "repeat", token: known, cookie: true, repeat: true, wantDeleted: true, status: 200},
		{name: "missing cookie", status: 200},
		{name: "unknown token", token: strings.Repeat("3", 64), cookie: true, status: 200},
		{name: "empty token", cookie: true, status: 200},
		{name: "short token", token: "abc", cookie: true, status: 200},
		{name: "long token", token: strings.Repeat("1", 65), cookie: true, status: 200},
		{name: "closed database", token: known, cookie: true, closed: true, status: 500},
		{name: "delete failure", token: known, cookie: true, rejectDelete: true, status: 500},
		{name: "no cookie needs no database", closed: true, status: 200},
		{name: "invalid length needs no database", token: "abc", cookie: true, closed: true, status: 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := testApplication(t)
			expires := time.Now().Add(time.Hour).Unix()
			knownExpires := expires
			if tc.expired {
				knownExpires = time.Now().Add(-time.Hour).Unix()
			}
			if _, err := app.db.Exec("INSERT INTO admin_sessions VALUES (?, ?), (?, ?)", knownHash, knownExpires, otherHash, expires); err != nil {
				t.Fatal(err)
			}
			before, err := app.readCourseItems(1)
			if err != nil {
				t.Fatal(err)
			}
			if tc.rejectDelete {
				// 保持查询可用，只让删除失败，验证 handler 不会假报成功或终止进程。
				if _, err := app.db.Exec(`CREATE TRIGGER reject_session_delete BEFORE DELETE ON admin_sessions
					BEGIN SELECT RAISE(ABORT, 'test delete failure'); END;`); err != nil {
					t.Fatal(err)
				}
			}
			if tc.closed {
				if err := app.db.Close(); err != nil {
					t.Fatal(err)
				}
			}
			mux := app.routes()
			attempts := 1
			if tc.repeat {
				attempts = 2
			}
			for range attempts {
				r := httptest.NewRequest(http.MethodPost, "/api/admin/logout", nil)
				if tc.cookie {
					r.AddCookie(&http.Cookie{Name: "admin_session", Value: tc.token})
				}
				w := httptest.NewRecorder()
				mux.ServeHTTP(w, r)
				wantBody := `{"authenticated":false}`
				if tc.status == http.StatusInternalServerError {
					wantBody = `{"error":"internal_error"}`
				}
				if w.Code != tc.status || w.Body.String() != wantBody || w.Header().Get("Content-Type") != "application/json" {
					t.Fatalf("status=%d body=%s type=%q", w.Code, w.Body.String(), w.Header().Get("Content-Type"))
				}
				response := w.Result()
				cookies := response.Cookies()
				response.Body.Close()
				if tc.status == http.StatusInternalServerError {
					if len(cookies) != 0 {
						t.Fatal("failed logout must not clear the cookie")
					}
				} else {
					if len(cookies) != 1 {
						t.Fatalf("clearing cookies=%d", len(cookies))
					}
					cookie := cookies[0]
					if cookie.Name != "admin_session" || cookie.Value != "" || cookie.Path != "/" || cookie.Domain != "" || cookie.MaxAge >= 0 || !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode || cookie.Secure {
						t.Fatal("incorrect local clearing cookie attributes")
					}
				}
			}
			if tc.closed {
				return
			}
			// 直接检查数据库，避免校验函数也出错时把“校验失败”误当作“删除成功”。
			wantCount := 1
			if tc.wantDeleted {
				wantCount = 0
			}
			var count int
			if err := app.db.QueryRow("SELECT COUNT(*) FROM admin_sessions WHERE token_hash = ?", knownHash).Scan(&count); err != nil || count != wantCount {
				t.Fatalf("remaining target sessions=%d want=%d err=%v", count, wantCount, err)
			}
			var otherExpires int64
			if err := app.db.QueryRow("SELECT expires_at FROM admin_sessions WHERE token_hash = ?", otherHash).Scan(&otherExpires); err != nil || otherExpires != expires {
				t.Fatalf("unrelated session changed: expires=%d err=%v", otherExpires, err)
			}
			if tc.wantDeleted {
				statusRequest := httptest.NewRequest(http.MethodGet, "/api/admin/session", nil)
				statusRequest.AddCookie(&http.Cookie{Name: "admin_session", Value: known})
				statusResponse := httptest.NewRecorder()
				mux.ServeHTTP(statusResponse, statusRequest)
				if statusResponse.Code != http.StatusOK || statusResponse.Body.String() != `{"authenticated":false}` {
					t.Fatal("deleted session still reported as authenticated")
				}
				r := httptest.NewRequest(http.MethodPatch, "/api/learning-items/1/status", strings.NewReader(`{"status":"completed"}`))
				r.AddCookie(&http.Cookie{Name: "admin_session", Value: known})
				w := httptest.NewRecorder()
				mux.ServeHTTP(w, r)
				if w.Code != http.StatusUnauthorized {
					t.Fatalf("replayed cookie: status=%d", w.Code)
				}
			}
			got, err := app.readCourseItems(1)
			if err != nil || !reflect.DeepEqual(got, before) {
				t.Fatalf("logout or rejected replay changed learning items: err=%v", err)
			}
		})
	}
}

func TestAdminSessionRoute(t *testing.T) {
	known := strings.Repeat("1", 64)
	sum := sha256.Sum256([]byte(known))
	digest := hex.EncodeToString(sum[:])
	for _, tc := range []struct {
		name, cookieName, token string
		expired, closed, valid  bool
	}{
		{name: "valid", cookieName: "admin_session", token: known, valid: true},
		{name: "missing cookie"},
		{name: "unknown token", cookieName: "admin_session", token: strings.Repeat("2", 64)},
		{name: "expired", cookieName: "admin_session", token: known, expired: true},
		{name: "empty token", cookieName: "admin_session"},
		{name: "short token", cookieName: "admin_session", token: "abc"},
		{name: "long token", cookieName: "admin_session", token: strings.Repeat("1", 65)},
		{name: "wrong cookie name", cookieName: "other_cookie", token: known},
		{name: "database failure", cookieName: "admin_session", token: known, closed: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := testApplication(t)
			expires := time.Now().Add(time.Hour).Unix()
			if tc.expired {
				expires = time.Now().Add(-time.Hour).Unix()
			}
			if _, err := app.db.Exec("INSERT INTO admin_sessions VALUES (?, ?)", digest, expires); err != nil {
				t.Fatal(err)
			}
			if tc.closed {
				if err := app.db.Close(); err != nil {
					t.Fatal(err)
				}
			}
			r := httptest.NewRequest(http.MethodGet, "/api/admin/session", nil)
			if tc.cookieName != "" {
				r.AddCookie(&http.Cookie{Name: tc.cookieName, Value: tc.token})
			}
			w := httptest.NewRecorder()
			app.routes().ServeHTTP(w, r)
			wantStatus, wantBody := http.StatusOK, `{"authenticated":false}`
			if tc.valid {
				wantBody = `{"authenticated":true}`
			}
			if tc.closed {
				wantStatus, wantBody = http.StatusInternalServerError, `{"error":"internal_error"}`
			}
			if w.Code != wantStatus || w.Body.String() != wantBody {
				t.Fatalf("status=%d body=%s; want status=%d body=%s", w.Code, w.Body.String(), wantStatus, wantBody)
			}
			if w.Header().Get("Content-Type") != "application/json" || w.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("missing JSON or no-store response header")
			}
			if len(w.Header().Values("Set-Cookie")) != 0 {
				t.Fatal("status query must not create, renew or clear a cookie")
			}
			if !tc.closed {
				// 包括过期会话在内，查询不得删除记录、创建会话或延长有效期。
				var count int
				if err := app.db.QueryRow("SELECT COUNT(*) FROM admin_sessions").Scan(&count); err != nil || count != 1 {
					t.Fatalf("session count=%d err=%v", count, err)
				}
				var storedExpires int64
				if err := app.db.QueryRow("SELECT expires_at FROM admin_sessions WHERE token_hash = ?", digest).Scan(&storedExpires); err != nil || storedExpires != expires {
					t.Fatalf("session changed: expires=%d err=%v", storedExpires, err)
				}
			}
		})
	}
}
