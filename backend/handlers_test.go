package main

import (
	"database/sql"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func testApplication(t *testing.T) *application {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "test.db")+"?"+sqlitePragmas)
	if err != nil {
		t.Fatal(err)
	}
	// 默认用一个连接，并发测试单独放宽上限。
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	for _, file := range []string{"schema.sql", "seed.example.sql"} {
		script, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(string(script)); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
	}
	return &application{db: db}
}

func getResponse(t *testing.T, app *application, path string, status int) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	app.routes().ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	if w.Code != status || w.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("%s: status=%d type=%q body=%s", path, w.Code, w.Header().Get("Content-Type"), w.Body.String())
	}
	return w
}

func TestAdminInsertFriendLinkRoute(t *testing.T) {
	app := testApplication(t)
	const origin = "http://127.0.0.1:5175"
	app.adminOrigin = origin
	token, err := app.createAdminSession()
	if err != nil {
		t.Fatal(err)
	}
	mux := app.routes()
	post := func(withSession bool, origins []string, mediaType, input string, status int) map[string]any {
		t.Helper()
		r := httptest.NewRequest(http.MethodPost, "/api/admin/friends", strings.NewReader(input))
		if withSession {
			r.AddCookie(&http.Cookie{Name: "admin_session", Value: token})
		}
		for _, value := range origins {
			r.Header.Add("Origin", value)
		}
		r.Header.Set("Content-Type", mediaType)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		var got map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != status ||
			w.Header().Get("Content-Type") != "application/json" || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("want %d and one JSON object, got %d %s, err=%v", status, w.Code, w.Body, err)
		}
		return got
	}

	const valid = `{"name":" 纸船 ","url":"https://Paper.example:443/blog/","icon_url":" "}`
	const media = "application/json"
	trusted := []string{origin}
	if got := post(false, trusted, media, valid, 401); got["error"] != "unauthorized" {
		t.Fatalf("anonymous request: %v", got)
	}
	for _, sources := range [][]string{nil, {""}, {"null"}, {"http://127.0.0.1:5173"}, {"https://other.example"}, {origin, origin}} {
		if got := post(true, sources, media, valid, 403); got["error"] != "forbidden_origin" {
			t.Fatalf("origins %v: %v", sources, got)
		}
	}
	invalid := post(true, trusted, media, `{"name":"纸船","url":"http://paper.example"}`, 400)
	if invalid["error"] != "invalid_input" || invalid["field"] != "url" || invalid["message"] == nil {
		t.Fatalf("invalid address: %v", invalid)
	}
	if got := post(true, trusted, media, strings.Repeat("x", maxFriendLinkBytes+1), 413); got["error"] != "body_too_large" {
		t.Fatalf("oversized request: %v", got)
	}
	if got := post(true, trusted, "text/plain", valid, 415); got["error"] != "unsupported_media_type" {
		t.Fatalf("wrong media type: %v", got)
	}
	var count int
	if err := app.db.QueryRow("SELECT count(*) FROM friend_links").Scan(&count); err != nil || count != 0 {
		t.Fatalf("rows after rejected requests: %d, err=%v", count, err)
	}
	if got := post(true, trusted, media, valid, 201); got["update"] != true {
		t.Fatalf("create response: %v", got)
	}
	var logs strings.Builder
	defer log.SetOutput(log.Writer())
	log.SetOutput(&logs)
	duplicate := `{"name":"改名","url":"https://paper.example/blog"}`
	if got := post(true, trusted, media, duplicate, 409); got["error"] != "site_already_exists" {
		t.Fatalf("duplicate site: %v", got)
	}
	if app.db.Stats().InUse != 0 {
		t.Fatal("site conflict left a transaction open")
	}
	if logs.Len() != 0 {
		t.Fatalf("unexpected error log on site conflict: %s", logs.String())
	}
	app.db.SetMaxIdleConns(0)
	w := getResponse(t, app, "/api/friends", http.StatusOK)
	var links []publicFriendLink
	want := []publicFriendLink{{Name: "纸船", URL: "https://Paper.example:443/blog/"}}
	if err := json.Unmarshal(w.Body.Bytes(), &links); err != nil || !reflect.DeepEqual(links, want) {
		t.Fatalf("public links after reconnect: %s, err=%v", w.Body, err)
	}
	if _, err := app.db.Exec("DROP TABLE friend_links"); err != nil {
		t.Fatal(err)
	}
	if got := post(true, trusted, media, valid, 500); !reflect.DeepEqual(got, map[string]any{"error": "internal_error"}) {
		t.Fatalf("database failure: %v", got)
	}
	if app.db.Stats().InUse != 0 {
		t.Fatal("cleanup failure left a transaction open")
	}
	if strings.Count(logs.String(), "POST /api/admin/friends") != 1 || !strings.Contains(logs.String(), "friend_links") {
		t.Fatalf("expected one log with the database error, got %q", logs.String())
	}
}

func TestAdminFriendLinks(t *testing.T) {
	const path = "/api/admin/friends"
	app := testApplication(t)
	getResponse(t, app, path, http.StatusUnauthorized)
	token, err := app.createAdminSession()
	if err != nil {
		t.Fatal(err)
	}
	mux := app.routes()
	get := func(query string, status int) string {
		t.Helper()
		r := httptest.NewRequest(http.MethodGet, path+query, nil)
		r.AddCookie(&http.Cookie{Name: "admin_session", Value: token})
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != status || w.Header().Get("Content-Type") != "application/json" || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("GET %s: status=%d body=%s", path+query, w.Code, w.Body)
		}
		return w.Body.String()
	}
	if body := get("", 200); body != "[]" {
		t.Fatalf("empty list: %s", body)
	}
	now := time.Now().Unix()
	_, err = app.db.Exec(`
		INSERT INTO friend_links
			(site_key, name, url, icon_url, friend_url, source, status, version, pending_ip_key, created_at, updated_at)
		VALUES
			('a.example','A','https://a.example/',NULL,NULL,'admin','approved',1,NULL,1,1),
			('b.example','B','https://b.example/',NULL,'https://b.example/f','visitor','rejected',2,NULL,1,2),
			('c.example','C','https://c.example/',NULL,NULL,'admin','disabled',3,NULL,1,3),
			('d.example','D','https://d.example/','https://cdn.example/d','https://d.example/f','visitor','pending',9,zeroblob(32),?,?)
	`, now-60, now)
	if err != nil {
		t.Fatal(err)
	}
	var rows []map[string]any
	body := get("", 200)
	if err := json.Unmarshal([]byte(body), &rows); err != nil || len(rows) != 4 {
		t.Fatalf("admin list: %s, err=%v", body, err)
	}
	// 比较完整 JSON 对象，避免忽略错误返回的 IP 标识或邮件字段。
	want := map[string]any{
		"id": float64(4), "site_key": "d.example", "name": "D", "url": "https://d.example/",
		"icon_url": "https://cdn.example/d", "friend_url": "https://d.example/f",
		"source": "visitor", "status": "pending", "version": float64(9),
		"created_at": time.Unix(now-60, 0).Format(time.RFC3339),
		"updated_at": time.Unix(now, 0).Format(time.RFC3339),
		"expires_at": time.Unix(now-60+604800, 0).Format(time.RFC3339),
	}
	if !reflect.DeepEqual(rows[0], want) || rows[3]["icon_url"] != nil || rows[3]["friend_url"] != nil {
		t.Fatalf("unexpected admin fields: %s", body)
	}
	for i, status := range []string{"pending", "disabled", "rejected", "approved"} {
		var filtered []map[string]any
		body := get("?status="+status, 200)
		if err := json.Unmarshal([]byte(body), &filtered); err != nil || len(filtered) != 1 ||
			rows[i]["status"] != status || !reflect.DeepEqual(filtered[0], rows[i]) || (i > 0 && rows[i]["expires_at"] != nil) {
			t.Fatalf("filter %s: %s, err=%v", status, body, err)
		}
	}
	for _, query := range []string{"?status=", "?status=unknown", "?status=pending&status=approved", "?status=%zz"} {
		if body := get(query, 400); !strings.Contains(body, `"error":"invalid_input"`) {
			t.Fatalf("invalid filter %s: %s", query, body)
		}
	}
	if _, err := app.db.Exec("DROP TABLE friend_links"); err != nil {
		t.Fatal(err)
	}
	if body := get("", 500); body != `{"error":"internal_error"}` {
		t.Fatalf("database error: %s", body)
	}
}

func TestChangeFriendLinkStatusRoute(t *testing.T) {
	app := testApplication(t)
	const origin = "http://127.0.0.1:5173"
	app.adminOrigin = origin
	token, err := app.createAdminSession()
	if err != nil {
		t.Fatal(err)
	}
	_, err = app.db.Exec(`
		INSERT INTO friend_links (id, site_key, name, url, source, status, created_at, updated_at)
		VALUES (7, 'a.example', '纸船', 'https://a.example/', 'admin', 'approved', 1, 1),
		       (9, 'a.example', '旧站', 'https://a.example/', 'admin', 'disabled', 1, 1)
	`)
	if err != nil {
		t.Fatal(err)
	}
	mux := app.routes()
	patch := func(id, body, source, media string, loggedIn bool, status int) map[string]any {
		t.Helper()
		r := httptest.NewRequest(http.MethodPatch, "/api/admin/friends/"+id, strings.NewReader(body))
		if loggedIn {
			r.AddCookie(&http.Cookie{Name: "admin_session", Value: token})
		}
		if source != "" {
			r.Header.Set("Origin", source)
		}
		r.Header.Set("Content-Type", media)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		var result map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || w.Code != status || (status != 200 && result["error"] == nil) {
			t.Fatalf("PATCH %s: want %d, got %d %s, err=%v", id, status, w.Code, w.Body, err)
		}
		return result
	}
	const media = "application/json"
	const v1 = `{"action":"disable","version":1}`
	const restoreV1 = `{"action":"restore","version":1}`
	patch("7", v1, origin, media, false, 401)
	patch("7", v1, "", media, true, 403)
	patch("7", v1, "https://other.example", media, true, 403)
	patch("7", v1, origin, "text/plain", true, 415)
	patch("7", v1+strings.Repeat(" ", maxFriendLinkBytes), origin, media, true, 413)
	for _, id := range []string{"0", "-1", "abc", "9223372036854775808"} {
		patch(id, v1, origin, media, true, 400)
	}
	for _, body := range []string{
		`{"action":"disable"}`, `{"action":"disable","version":0}`, `{"action":"disable","version":-1}`,
		`{"version":1}`, `{"action":"approved","version":1}`, `{"status":"disabled","version":1}`,
		`{"action":"disable","version":1,"version":1}`, v1 + "{}",
	} {
		patch("7", body, origin, media, true, 400)
	}
	patch("8", v1, origin, media, true, 404)
	// 7 已发布，9 已下架但与 7 同站，两种冲突需要给出不同的错误码。
	if got := patch("7", restoreV1, origin, media, true, 409); got["error"] != "friend_link_conflict" {
		t.Fatalf("restore published link: %v", got)
	}
	if got := patch("9", restoreV1, origin, media, true, 409); got["error"] != "site_already_exists" {
		t.Fatalf("restore duplicate site: %v", got)
	}

	// A 和 B 同时看到版本 1。A 下架后，即便带最新版本，也不能再次下架。
	got := patch("7", v1, origin, media, true, 200)
	if got["id"] != float64(7) || got["version"] != float64(2) || got["status"] != "disabled" || got["name"] != "纸船" {
		t.Fatalf("updated link: %v", got)
	}
	patch("7", v1, origin, media, true, 409)
	patch("7", `{"action":"disable","version":2}`, origin, media, true, 409)
	app.db.SetMaxIdleConns(0)
	if w := getResponse(t, app, "/api/friends", 200); w.Body.String() != "[]" {
		t.Fatalf("disabled link still public: %s", w.Body)
	}

	// 恢复也走同一条 PATCH 路由，只有当前版本才能恢复。
	patch("7", restoreV1, origin, media, true, 409)
	got = patch("7", `{"action":"restore","version":2}`, origin, media, true, 200)
	if got["id"] != float64(7) || got["version"] != float64(3) || got["status"] != "approved" || got["name"] != "纸船" {
		t.Fatalf("restored link: %v", got)
	}
	// 恢复后状态重新满足下架条件，只有版本号能拦住 B 的旧请求。
	if conflict := patch("7", v1, origin, media, true, 409); conflict["error"] != "friend_link_conflict" {
		t.Fatalf("stale request: %v", conflict)
	}
	links, err := app.getAllFriendLinks("approved")
	if err != nil || len(links) != 1 || links[0].Version != 3 {
		t.Fatalf("stale request changed record: %+v, err=%v", links, err)
	}
	if got := patch("7", `{"action":"disable","version":3}`, origin, media, true, 200); got["version"] != float64(4) {
		t.Fatalf("refreshed request: %v", got)
	}

	// 10 和已下架的 7、9 同站，审核只操作本次申请。11 用于验证拒绝。
	_, err = app.db.Exec(`
		INSERT INTO friend_links
			(id, site_key, name, url, friend_url, source, status, created_at, updated_at, pending_ip_key, notify_after)
		VALUES (10, 'a.example', '新站', 'https://a.example/', 'https://a.example/f', 'visitor', 'pending', unixepoch(), unixepoch(), zeroblob(32), unixepoch()),
		       (11, 'b.example', '小岛', 'https://b.example/', 'https://b.example/f', 'visitor', 'pending', unixepoch(), unixepoch(), randomblob(32), unixepoch())
	`)
	if err != nil {
		t.Fatal(err)
	}
	const approve = `{"action":"approve","version":1}`
	const reject = `{"action":"reject","version":1}`
	// 同站有待审时不能恢复旧记录，但可以单独删除已下架的 9。
	const deleteV1 = `{"action":"delete","version":1}`
	patch("9", deleteV1, origin, media, false, 401)
	patch("9", deleteV1, "", media, true, 403)
	patch("10", deleteV1, origin, media, true, 409)
	if got := patch("9", deleteV1, origin, media, true, 200); got["id"] != float64(9) ||
		got["version"] != float64(1) || got["status"] != "disabled" || got["name"] != "旧站" {
		t.Fatalf("deleted link: %v", got)
	}
	if got := patch("9", deleteV1, origin, media, true, 404); got["error"] != "friend_link_not_found" {
		t.Fatalf("repeat deletion: %v", got)
	}
	patch("10", approve, origin, media, false, 401)
	patch("11", reject, "", media, true, 403)
	patch("10", v1, origin, media, true, 409)
	patch("11", `{"action":"reject","version":2}`, origin, media, true, 409)
	for _, tc := range []struct{ id, body, status string }{
		{"10", approve, "approved"},
		{"11", reject, "rejected"},
	} {
		got := patch(tc.id, tc.body, origin, media, true, 200)
		if got["status"] != tc.status || got["version"] != float64(2) || got["expires_at"] != nil || got["source"] != "visitor" {
			t.Fatalf("review response: %v", got)
		}
	}
	patch("10", reject, origin, media, true, 409)
	patch("11", approve, origin, media, true, 409)
	patch("11", `{"action":"approve","version":2}`, origin, media, true, 409)
	// 7 从版本 2 恢复又下架，旧页面不能删除版本 4。同站已发布的 10 必须保留。
	const deleteV2 = `{"action":"delete","version":2}`
	for _, id := range []string{"7", "10", "11"} {
		if got := patch(id, deleteV2, origin, media, true, 409); got["error"] != "friend_link_conflict" {
			t.Fatalf("delete conflict for %s: %v", id, got)
		}
	}
	patch("7", `{"action":"delete","version":4}`, origin, media, true, 200)
	patch("7", `{"action":"restore","version":4}`, origin, media, true, 404)
	var reviewed int
	err = app.db.QueryRow(`
		SELECT count(*) FROM friend_links
		WHERE ((id = 10 AND status = 'approved') OR (id = 11 AND status = 'rejected'))
		  AND version = 2 AND pending_ip_key IS NULL AND notify_after IS NULL
	`).Scan(&reviewed)
	if err != nil || reviewed != 2 {
		t.Fatalf("reviewed rows after reconnect: %d, err=%v", reviewed, err)
	}
	if public, err := app.readPublicFriendLinks(); err != nil || len(public) != 1 || public[0].Name != "新站" {
		t.Fatalf("public links after review: %+v, err=%v", public, err)
	}
	if _, err := app.db.Exec("DROP TABLE friend_links"); err != nil {
		t.Fatal(err)
	}
	if got := patch("7", v1, origin, media, true, 500); !reflect.DeepEqual(got, map[string]any{"error": "internal_error"}) {
		t.Fatalf("database failure: %v", got)
	}
}

func TestPublicFriendLinks(t *testing.T) {
	app := testApplication(t)
	const path = "/api/friends"
	if body := getResponse(t, app, path, http.StatusOK).Body.String(); strings.TrimSpace(body) != "[]" {
		t.Fatalf("empty list: %s", body)
	}
	_, err := app.db.Exec(`
		INSERT INTO friend_links
			(site_key, name, url, source, status, friend_url, pending_ip_key, created_at, updated_at)
		VALUES
			('a.example', 'A', 'https://a.example/', 'visitor', 'pending', 'https://a.example/links', zeroblob(32), 1, 1),
			('b.example', '纸船', 'https://b.example/', 'visitor', 'approved', 'https://b.example/links', NULL, 2, 2),
			('c.example', 'C', 'https://c.example/', 'visitor', 'rejected', 'https://c.example/links', NULL, 3, 3),
			('d.example', 'D', 'https://d.example/', 'admin', 'disabled', NULL, NULL, 4, 4)
	`)
	if err != nil {
		t.Fatal(err)
	}
	w := getResponse(t, app, path, http.StatusOK)
	// 逐个核对公开字段，避免反序列化到结构体时忽略意外暴露的审核资料。
	var got []map[string]any
	want := []map[string]any{{"name": "纸船", "url": "https://b.example/", "icon_url": nil}}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("public friend links: %s, err=%v", w.Body, err)
	}
	if _, err := app.db.Exec("DROP TABLE friend_links"); err != nil {
		t.Fatal(err)
	}
	w = getResponse(t, app, path, http.StatusInternalServerError)
	if body := strings.TrimSpace(w.Body.String()); body != `{"error":"internal_error"}` {
		t.Fatalf("database error: %s", body)
	}
}

func TestPublicRepositories(t *testing.T) {
	app := testApplication(t)
	const path = "/api/github/repositories/gulfcode-cn"
	if body := getResponse(t, app, path, http.StatusOK).Body.String(); strings.TrimSpace(body) != "[]" {
		t.Fatalf("empty list: %s", body)
	}
	_, err := app.db.Exec(`
		INSERT INTO repository (id, login, name, html_url, created_at, selected) VALUES
			(1, 'gulfcode-cn', 'blog', 'https://example.org/blog', 123, 1),
			(2, 'gulfcode-cn', 'draft', 'https://example.org/draft', 123, 0),
			(3, 'other', 'other', 'https://example.org/other', 123, 1)
	`)
	if err != nil {
		t.Fatal(err)
	}
	w := getResponse(t, app, path, http.StatusOK)
	var repos []repository
	if err := json.Unmarshal(w.Body.Bytes(), &repos); err != nil || len(repos) != 1 || repos[0].ID != 1 {
		t.Fatalf("selected repositories: %s, err=%v", w.Body.String(), err)
	}
	if _, err := app.db.Exec("DROP TABLE repository"); err != nil {
		t.Fatal(err)
	}
	w = getResponse(t, app, path, http.StatusInternalServerError)
	if body := strings.TrimSpace(w.Body.String()); body != `{"error":"internal_error"}` {
		t.Fatalf("database error: %s", body)
	}
}

func TestAdminRepositoryList(t *testing.T) {
	app := testApplication(t)
	const path = "/api/admin/github/repositories"
	getResponse(t, app, path, http.StatusUnauthorized)
	token, err := app.createAdminSession()
	if err != nil {
		t.Fatal(err)
	}
	mux := app.routes()
	get := func(status int) string {
		t.Helper()
		r := httptest.NewRequest(http.MethodGet, path, nil)
		r.AddCookie(&http.Cookie{Name: "admin_session", Value: token})
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != status || w.Header().Get("Content-Type") != "application/json" {
			t.Fatalf("admin repository list: status=%d type=%q body=%s", w.Code, w.Header().Get("Content-Type"), w.Body)
		}
		return w.Body.String()
	}
	if body := get(http.StatusOK); body != "[]" {
		t.Fatalf("empty list: %s", body)
	}
	_, err = app.db.Exec(`
		INSERT INTO repository (id, login, name, html_url, created_at, selected) VALUES
			(1, 'gulfcode-cn', 'blog', 'https://example.org/blog', 123, 1),
			(2, 'gulfcode-cn', 'draft', 'https://example.org/draft', 123, 0),
			(3, 'other', 'other', 'https://example.org/other', 123, 1)
	`)
	if err != nil {
		t.Fatal(err)
	}
	var repos []struct {
		ID       int64  `json:"id"`
		Name     string `json:"name"`
		Selected *bool  `json:"selected"`
	}
	body := get(http.StatusOK)
	if err := json.Unmarshal([]byte(body), &repos); err != nil || len(repos) != 2 {
		t.Fatalf("admin list: %q, err=%v", body, err)
	}
	want := map[int64]string{1: "blog", 2: "draft"}
	for _, repo := range repos {
		name, ok := want[repo.ID]
		if !ok || repo.Name != name || repo.Selected == nil || *repo.Selected != (repo.ID == 1) {
			t.Fatalf("unexpected repository in %s", body)
		}
		delete(want, repo.ID)
	}
	if _, err := app.db.Exec("DROP TABLE repository"); err != nil {
		t.Fatal(err)
	}
	if body := get(http.StatusInternalServerError); body != `{"error":"internal_error"}` {
		t.Fatalf("database error: %s", body)
	}
}

func TestRepositorySelectionRoute(t *testing.T) {
	app := testApplication(t)
	_, err := app.db.Exec(`INSERT INTO repository (id, login, name, html_url, created_at) VALUES
		(7, 'gulfcode-cn', 'blog', 'https://example.org/blog', 1),
		(8, 'other', 'other', 'https://example.org/other', 1)`)
	if err != nil {
		t.Fatal(err)
	}
	token, err := app.createAdminSession()
	if err != nil {
		t.Fatal(err)
	}
	mux := app.routes()
	patch := func(id string, admin bool, code int, body string) {
		t.Helper()
		r := httptest.NewRequest(http.MethodPatch, "/api/github/repositories/select/"+id, nil)
		if admin {
			r.AddCookie(&http.Cookie{Name: "admin_session", Value: token})
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != code || w.Body.String() != body {
			t.Errorf("PATCH %s: got %d %s, want %d %s", id, w.Code, w.Body.String(), code, body)
		}
	}
	patch("7", false, 401, `{"error":"unauthorized"}`)
	for _, id := range []string{"abc", "0", "-1", "9223372036854775808"} {
		patch(id, true, 400, `{"error":"invalid_repository_id"}`)
	}
	patch("9", true, 404, `{"error":"repository_not_found"}`)
	patch("8", true, 404, `{"error":"repository_not_found"}`)
	var otherSelected int
	if err := app.db.QueryRow("SELECT selected FROM repository WHERE id = 8").Scan(&otherSelected); err != nil || otherSelected != 0 {
		t.Fatalf("other repository: selected=%d err=%v", otherSelected, err)
	}
	const publicPath = "/api/github/repositories/gulfcode-cn"
	const changed = `{"selected_status_changed":true}`
	patch("7", true, 200, changed)
	w := getResponse(t, app, publicPath, http.StatusOK)
	var repos []repository
	if err := json.Unmarshal(w.Body.Bytes(), &repos); err != nil || len(repos) != 1 || repos[0].ID != 7 {
		t.Errorf("after selection: %s, err=%v", w.Body.String(), err)
	}
	patch("7", true, 200, changed)
	if w := getResponse(t, app, publicPath, http.StatusOK); w.Body.String() != "[]" {
		t.Errorf("after deselection: %s", w.Body.String())
	}
	if _, err := app.db.Exec("DROP TABLE repository"); err != nil {
		t.Fatal(err)
	}
	patch("7", true, 500, `{"error":"internal_error"}`)
}

func TestAdminRepositorySync(t *testing.T) {
	const path = "/api/github/repositories/gulfcode-cn/sync"
	for _, tc := range []struct {
		name         string
		authorized   bool
		upstreamDown bool
		rejectSave   bool
		wantCode     int
		wantBody     string
	}{
		{"visitor", false, false, false, 401, `{"error":"unauthorized"}`},
		{"admin", true, false, false, 200, `{"synced":true}`},
		{"GitHub unavailable", true, true, false, 500, `{"error":"internal_error"}`},
		{"write rejected", true, false, true, 500, `{"error":"internal_error"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := testApplication(t)
			_, err := app.db.Exec(`INSERT INTO repository (id, login, name, html_url, created_at, selected)
				VALUES (7, 'gulfcode-cn', 'before', 'https://example.org/before', 1, 1)`)
			if err != nil {
				t.Fatal(err)
			}
			if tc.rejectSave {
				_, err := app.db.Exec(`CREATE TRIGGER reject_update BEFORE UPDATE ON repository
					BEGIN SELECT RAISE(ABORT, 'simulated database failure'); END`)
				if err != nil {
					t.Fatal(err)
				}
			}
			calls := 0
			original := http.DefaultTransport
			t.Cleanup(func() { http.DefaultTransport = original })
			http.DefaultTransport = githubTestTransport(func(r *http.Request) (*http.Response, error) {
				calls++
				if r.Method != http.MethodGet || r.URL.Host != "api.github.com" || r.URL.Path != "/users/gulfcode-cn/repos" {
					t.Fatalf("unexpected GitHub request: %s %s", r.Method, r.URL)
				}
				if tc.upstreamDown {
					return &http.Response{StatusCode: http.StatusServiceUnavailable, Body: http.NoBody}, nil
				}
				body := `[{"id":7,"name":"after","html_url":"https://example.org/after","created_at":"2026-01-01T00:00:00Z"}]`
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			r := httptest.NewRequest(http.MethodPost, path, nil)
			if tc.authorized {
				token, err := app.createAdminSession()
				if err != nil {
					t.Fatal(err)
				}
				r.AddCookie(&http.Cookie{Name: "admin_session", Value: token})
			}
			w := httptest.NewRecorder()
			app.routes().ServeHTTP(w, r)
			if w.Code != tc.wantCode || w.Body.String() != tc.wantBody {
				t.Fatalf("got %d %s, want %d %s", w.Code, w.Body.String(), tc.wantCode, tc.wantBody)
			}
			if (!tc.authorized && calls != 0) || (tc.authorized && calls != 1) {
				t.Fatalf("authorized=%t, GitHub requests=%d", tc.authorized, calls)
			}
			name := "before"
			if tc.wantCode == http.StatusOK {
				name = "after"
			}
			repos, err := app.readGitHubRepositories("gulfcode-cn")
			if err != nil || len(repos) != 1 || repos[0].ID != 7 || repos[0].Name != name {
				t.Fatalf("expected selected repository %q, got %v, err=%v", name, repos, err)
			}
		})
	}
}

func TestPublicContributionSnapshot(t *testing.T) {
	const date = "2026-11-24"
	for _, tc := range []struct {
		name   string
		synced bool
		count  int
	}{
		{"not synced", false, 0},
		{"synced without contributions", true, 0},
		{"synced with contributions", true, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := testApplication(t)
			if tc.synced {
				_, err := app.db.Exec("INSERT INTO contribution_calendar (login, covered_from, covered_through, synced_at) VALUES ('gulfcode-cn', ?, ?, 1)", date, date)
				if err != nil {
					t.Fatal(err)
				}
			}
			if tc.count > 0 {
				_, err := app.db.Exec("INSERT INTO day (contributor_login, date, contribution_count, contribution_level) VALUES ('gulfcode-cn', ?, ?, 'FIRST_QUARTILE')", date, tc.count)
				if err != nil {
					t.Fatal(err)
				}
			}
			w := getResponse(t, app, "/api/github/contributions", http.StatusOK)
			var body struct {
				Calendar jsontext.Value    `json:"calendar"`
				Days     []ContributionDay `json:"days"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body.Days == nil || (tc.count == 0 && len(body.Days) != 0) {
				t.Fatalf("unexpected days: %s", w.Body.String())
			}
			if !tc.synced {
				if string(body.Calendar) != "null" {
					t.Fatalf("expected explicit null calendar: %s", w.Body.String())
				}
				return
			}
			var calendar contributionCalendarMetadata
			if err := json.Unmarshal(body.Calendar, &calendar); err != nil {
				t.Fatal(err)
			}
			if calendar.CoveredFrom != date || calendar.CoveredThrough != date || calendar.SyncedAt.Unix() != 1 {
				t.Fatalf("unexpected calendar: %s", body.Calendar)
			}
			if tc.count > 0 && (len(body.Days) != 1 || body.Days[0].Date != date || body.Days[0].ContributionCount != tc.count) {
				t.Fatalf("unexpected contribution: %v", body.Days)
			}
		})
	}
}

func TestCourseItemsFilterOrderAndJSONContract(t *testing.T) {
	app := testApplication(t)
	_, err := app.db.Exec(`
		INSERT INTO course_editions VALUES (2,'Other course','Test','https://example.com/other');
		INSERT INTO learning_items (id,course_edition_id,kind,title,status,position)
		VALUES (4,2,'lecture','Other course item','not_started',0),
		       (5,1,'lecture','Earlier item','not_started',0),
		       (6,1,'lecture','Tied item','not_started',1);`)
	if err != nil {
		t.Fatal(err)
	}
	w := getResponse(t, app, "/api/course-editions/1/items", http.StatusOK)
	var items []CourseItem
	if err := json.Unmarshal(w.Body.Bytes(), &items); err != nil {
		t.Fatal(err)
	}
	wantIDs := []int{5, 1, 6, 2, 3}
	if len(items) != len(wantIDs) {
		t.Fatalf("items: %+v", items)
	}
	for i, item := range items {
		if item.ID != wantIDs[i] || item.CourseEditionID != 1 {
			t.Fatalf("wrong filtering/order: %+v", items)
		}
	}
	if strings.Contains(w.Body.String(), `"course_edition_id"`) || !strings.Contains(w.Body.String(), `"edition_id":1`) {
		t.Fatalf("JSON contract changed: %s", w.Body.String())
	}
	// 同一处理函数必须从每次请求读取 ID，不能固定读取课程 1。
	w = getResponse(t, app, "/api/course-editions/2/items", http.StatusOK)
	if err := json.Unmarshal(w.Body.Bytes(), &items); err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].ID != 4 || items[0].CourseEditionID != 2 {
		t.Fatalf("wrong course 2 response: %s", w.Body.String())
	}
}

func TestCourseImportSchemaConstraints(t *testing.T) {
	app := testApplication(t)
	_, err := app.db.Exec(`
		INSERT INTO course_editions VALUES (2,'Other course','Test','https://example.com/other');
		INSERT INTO course_groups (id,course_edition_id,group_key,title)
		VALUES (10,1,'project-1','Project 1'), (20,2,'project-1','Project 1');
		INSERT INTO learning_items
		    (course_edition_id,item_key,kind,title,status,source_url,group_id)
		VALUES (1,'project-1a','project','Part A','not_started','https://example.com/1a',10),
		       (2,'project-1a','project','Part A','not_started','',20),
		       (1,'lecture-1','lecture','Lecture 1','not_started','',NULL);`)
	if err != nil {
		t.Fatal(err)
	}
	var sourceURL string
	var groupID int
	if err := app.db.QueryRow(`SELECT source_url,group_id FROM learning_items
		WHERE course_edition_id=1 AND item_key='project-1a'`).Scan(&sourceURL, &groupID); err != nil {
		t.Fatal(err)
	}
	if sourceURL != "https://example.com/1a" || groupID != 10 {
		t.Fatalf("wrong stored link/group: %q, %d", sourceURL, groupID)
	}
	for _, tc := range []struct{ name, query string }{
		{"duplicate group key", `INSERT INTO course_groups (course_edition_id,group_key,title) VALUES (1,'project-1','Duplicate')`},
		{"group without course", `INSERT INTO course_groups (course_edition_id,group_key,title) VALUES (999,'project-1','Missing')`},
		{"blank group key", `INSERT INTO course_groups (course_edition_id,group_key,title) VALUES (1,'','Blank')`},
		{"duplicate item key", `UPDATE learning_items SET item_key='project-1a' WHERE course_edition_id=1 AND item_key='lecture-1'`},
		{"blank item key", `UPDATE learning_items SET item_key='' WHERE item_key='lecture-1'`},
		{"cross-course group", `UPDATE learning_items SET group_id=20 WHERE course_edition_id=1 AND item_key='project-1a'`},
		{"missing group", `UPDATE learning_items SET group_id=999 WHERE item_key='lecture-1'`},
		{"null source URL", `UPDATE learning_items SET source_url=NULL WHERE item_key='lecture-1'`},
		{"delete used group", `DELETE FROM course_groups WHERE id=10`},
		{"delete used course", `DELETE FROM course_editions WHERE id=1`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := app.db.Exec(tc.query); err == nil {
				t.Fatal("expected constraint rejection")
			}
		})
	}
}

func TestLabItemsCanBeReadAndUpdated(t *testing.T) {
	app := testApplication(t)
	result, err := app.db.Exec(`INSERT INTO learning_items
		(course_edition_id,item_key,kind,title,status,source_url,position)
		VALUES (1,'lab-1','lab','Sample lab','not_started','https://example.com/lab/1',4)`)
	if err != nil {
		t.Fatal(err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	if err := app.updateCourseItemStatus(int(id), "completed"); err != nil {
		t.Fatal(err)
	}
	w := getResponse(t, app, "/api/course-editions/1/items", http.StatusOK)
	var items []CourseItem
	if err := json.Unmarshal(w.Body.Bytes(), &items); err != nil {
		t.Fatal(err)
	}
	if len(items) != 4 || items[3].Kind != "lab" || items[3].Status != "completed" {
		t.Fatalf("lab was lost or not updated: %+v", items)
	}
	if _, err := app.db.Exec("UPDATE learning_items SET kind='unknown' WHERE id=?", id); err == nil {
		t.Fatal("unknown learning kind must be rejected")
	}
}

func TestCourseItemErrorResponses(t *testing.T) {
	app := testApplication(t)
	for _, tc := range []struct {
		id   string
		code int
		body string
	}{
		{"abc", 400, `{"error":"invalid_edition_id"}`},
		{"0", 400, `{"error":"invalid_edition_id"}`},
		{"-1", 400, `{"error":"invalid_edition_id"}`},
		{"999999999999999999999999", 400, `{"error":"invalid_edition_id"}`},
		{"999", 404, `{"error":"course_edition_not_found"}`},
	} {
		t.Run(tc.id, func(t *testing.T) {
			w := getResponse(t, app, "/api/course-editions/"+tc.id+"/items", tc.code)
			if w.Body.String() != tc.body {
				t.Fatalf("unexpected body: %s", w.Body.String())
			}
		})
	}
	if err := app.db.Close(); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/api/course-editions", "/api/course-editions/1/items"} {
		w := getResponse(t, app, path, http.StatusInternalServerError)
		if w.Body.String() != `{"error":"internal_error"}` {
			t.Fatalf("internal error exposed: %s", w.Body.String())
		}
	}
}

func TestExistingEmptyCourseAndEmptyCourseList(t *testing.T) {
	app := testApplication(t)
	if _, err := app.db.Exec("DELETE FROM learning_items"); err != nil {
		t.Fatal(err)
	}
	w := getResponse(t, app, "/api/course-editions/1/items", http.StatusOK)
	if w.Body.String() != "[]" {
		t.Fatalf("empty list must be []: %s", w.Body.String())
	}
	w = getResponse(t, app, "/api/course-editions", http.StatusOK)
	var courses []CourseEdition
	if err := json.Unmarshal(w.Body.Bytes(), &courses); err != nil || len(courses) != 1 || courses[0].CourseName != "CS168" {
		t.Fatalf("course regression: %s; err=%v", w.Body.String(), err)
	}
	if courses[0].Progress != nil || !strings.Contains(w.Body.String(), `"progress":null`) {
		t.Fatalf("empty course must have null progress: %s", w.Body.String())
	}
	if _, err := app.db.Exec("DELETE FROM course_editions"); err != nil {
		t.Fatal(err)
	}
	w = getResponse(t, app, "/api/course-editions", http.StatusOK)
	if w.Body.String() != "[]" {
		t.Fatalf("empty courses must be []: %s", w.Body.String())
	}
}

func TestCourseOverviewUsesOnlyCurrentItems(t *testing.T) {
	app := testApplication(t)
	if _, err := app.db.Exec(`
		INSERT INTO course_editions (id, course_name, edition_label, source_url)
		VALUES (2, 'Outdated course', 'Spring', 'https://example.org/old'),
		       (3, 'New course', 'Fall', 'https://example.org/new');
		INSERT INTO learning_items (course_edition_id, kind, title, status, is_outdated)
		VALUES (1, 'lab', 'Old lab', 'completed', 1),
		       (2, 'project', 'Old project', 'completed', 1),
		       (3, 'lab', 'New lab', 'not_started', 0);
	`); err != nil {
		t.Fatal(err)
	}

	read := func() []CourseEdition {
		t.Helper()
		w := getResponse(t, app, "/api/course-editions", http.StatusOK)
		var courses []CourseEdition
		if err := json.Unmarshal(w.Body.Bytes(), &courses); err != nil || len(courses) != 3 {
			t.Fatalf("unexpected course list: %s; err=%v", w.Body.String(), err)
		}
		return courses
	}
	courses := read()
	if got := courses[0].Progress; got == nil || *got != (CourseProgress{Percentage: 50, Status: "in_progress"}) {
		t.Fatalf("mixed progress: %+v", got)
	}
	if got := courses[1].Progress; got != nil {
		t.Fatalf("only outdated items: %+v", got)
	}
	if got := courses[2].Progress; got == nil || *got != (CourseProgress{Percentage: 0, Status: "not_started"}) {
		t.Fatalf("zero progress: %+v", got)
	}
	for _, id := range []int{1, 2} {
		if err := app.updateCourseItemStatus(id, "completed"); err != nil {
			t.Fatal(err)
		}
	}
	if got := read()[0].Progress; got == nil || *got != (CourseProgress{Percentage: 100, Status: "completed"}) {
		t.Fatalf("progress after save: %+v", got)
	}
}

func TestRenameMigrationPreservesDataAndForeignKey(t *testing.T) {
	app := testApplication(t)
	// 将临时库恢复为用户原来的列名，随后执行真实迁移脚本。
	if _, err := app.db.Exec("ALTER TABLE learning_items RENAME COLUMN course_edition_id TO edition_id"); err != nil {
		t.Fatal(err)
	}
	script, err := os.ReadFile("migrations/001_rename_course_edition_id.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.db.Exec(string(script)); err != nil {
		t.Fatal(err)
	}
	items, err := app.readCourseItems(1)
	if err != nil || len(items) != 3 || items[1].Title != "开发样例 Homework 1" || items[1].Status != "in_progress" {
		t.Fatalf("migration changed data: %+v; err=%v", items, err)
	}
	if _, err := app.db.Exec("INSERT INTO learning_items (course_edition_id,kind,title,status) VALUES (999,'lecture','Invalid parent','not_started')"); err == nil {
		t.Fatal("foreign key no longer enforced")
	}
	if _, err := app.db.Exec("DELETE FROM course_editions WHERE id=1"); err == nil {
		t.Fatal("parent with learning items was deleted")
	}
}

func TestSessionMigrationPreservesCoursesAndSupportsSessions(t *testing.T) {
	app := testApplication(t)
	// 仅在临时库中模拟尚无会话表的旧版本。
	if _, err := app.db.Exec("DROP TABLE admin_sessions"); err != nil {
		t.Fatal(err)
	}
	coursesBefore := getResponse(t, app, "/api/course-editions", http.StatusOK).Body.String()
	itemsBefore := getResponse(t, app, "/api/course-editions/1/items", http.StatusOK).Body.String()
	script, err := os.ReadFile("migrations/002_add_admin_sessions.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.db.Exec(string(script)); err != nil {
		t.Fatal(err)
	}
	if got := getResponse(t, app, "/api/course-editions", http.StatusOK).Body.String(); got != coursesBefore {
		t.Fatal("session migration changed courses")
	}
	if got := getResponse(t, app, "/api/course-editions/1/items", http.StatusOK).Body.String(); got != itemsBefore {
		t.Fatal("session migration changed learning items")
	}
	var count int
	if err := app.db.QueryRow("SELECT COUNT(*) FROM admin_sessions").Scan(&count); err != nil || count != 0 {
		t.Fatalf("expected empty session table: count=%d err=%v", count, err)
	}
	token, err := app.createAdminSession()
	if err != nil {
		t.Fatal(err)
	}
	if valid, err := app.validateAdminSession(token); err != nil || !valid {
		t.Fatalf("session on migrated database: valid=%t err=%v", valid, err)
	}
}
