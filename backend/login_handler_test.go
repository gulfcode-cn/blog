package main

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/argon2"
)

func TestAdminLogin(t *testing.T) {
	record := passwordRecord{Salt: []byte("0123456789abcdef"), Time: 2, Memory: 19 * 1024, Threads: 1}
	record.Hash = argon2.IDKey([]byte("test-only-password"), record.Salt, record.Time, record.Memory, record.Threads, 32)
	for _, tc := range []struct {
		name, body, response string
		status               int
		closed               bool
	}{
		{"success", `{"password":"test-only-password"}`, `{"authenticated":true}`, 200, false},
		{"wrong password", `{"password":"wrong"}`, `{"error":"invalid_credentials"}`, 401, false},
		{"missing password", `{}`, `{"error":"invalid_credentials"}`, 401, false},
		{"malformed", `{`, `{"error":"invalid_json"}`, 400, false},
		{"empty body", ``, `{"error":"invalid_json"}`, 400, false},
		{"unknown field", `{"password":"test-only-password","extra":1}`, `{"error":"invalid_json"}`, 400, false},
		{"wrong type", `{"password":123}`, `{"error":"invalid_json"}`, 400, false},
		{"extra JSON", `{"password":"test-only-password"} {}`, `{"error":"invalid_json"}`, 400, false},
		{"database failure", `{"password":"test-only-password"}`, `{"error":"internal_error"}`, 500, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := testApplication(t)
			app.adminPassword = record
			if tc.closed {
				app.db.Close()
			}
			w := httptest.NewRecorder()
			before := time.Now().Add(24 * time.Hour).Unix()
			app.handleAdminLogin(w, httptest.NewRequest(http.MethodPost, "/api/admin/login", strings.NewReader(tc.body)))
			if w.Code != tc.status || w.Body.String() != tc.response || w.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("status=%d body=%s type=%s", w.Code, w.Body.String(), w.Header().Get("Content-Type"))
			}
			response := w.Result()
			defer response.Body.Close()
			cookies := response.Cookies()
			if tc.status != http.StatusOK {
				if len(cookies) != 0 {
					t.Error("failed login sets cookie")
				}
				if !tc.closed {
					var count int
					if err := app.db.QueryRow("SELECT COUNT(*) FROM admin_sessions").Scan(&count); err != nil || count != 0 {
						t.Fatalf("failed login should not create session: count=%d err=%v", count, err)
					}
				}
				return
			}
			if len(cookies) != 1 {
				t.Fatalf("cookies=%d", len(cookies))
			}
			cookie := cookies[0]
			if cookie.Name != "admin_session" || cookie.Path != "/" || !cookie.HttpOnly || cookie.Secure || cookie.SameSite != http.SameSiteStrictMode || cookie.MaxAge != 86400 || cookie.Domain != "" {
				t.Error("incorrect local cookie attributes")
			}
			raw, err := hex.DecodeString(cookie.Value)
			if err != nil || len(raw) != 32 {
				t.Fatal("invalid token")
			}
			sum := sha256.Sum256([]byte(cookie.Value))
			var storedHash string
			var expires int64
			if err := app.db.QueryRow("SELECT token_hash, expires_at FROM admin_sessions").Scan(&storedHash, &expires); err != nil {
				t.Fatal(err)
			}
			if storedHash != hex.EncodeToString(sum[:]) || storedHash == cookie.Value {
				t.Error("stored value is not the token digest")
			}
			if expires < before || expires > time.Now().Add(24*time.Hour).Unix() {
				t.Error("incorrect expiration")
			}
			var count int
			if err := app.db.QueryRow("SELECT COUNT(*) FROM admin_sessions").Scan(&count); err != nil || count != 1 {
				t.Fatal("login must create exactly one session")
			}
		})
	}
}

func TestLoginRouteRemainsUnregistered(t *testing.T) {
	app := testApplication(t)
	w := httptest.NewRecorder()
	app.routes().ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/admin/login", strings.NewReader(`{"password":"test-only-password"}`)))
	if w.Code != http.StatusNotFound || len(w.Result().Cookies()) != 0 {
		t.Fatal("login route unexpectedly exposed")
	}
	var count int
	if err := app.db.QueryRow("SELECT COUNT(*) FROM admin_sessions").Scan(&count); err != nil || count != 0 {
		t.Fatal("unregistered route created session")
	}
}
