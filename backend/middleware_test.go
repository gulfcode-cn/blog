package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequireAdmin(t *testing.T) {
	for _, tc := range []struct {
		name, cookieName, token, response string
		create, expired, closed           bool
		status, calls                     int
	}{
		{"missing cookie", "", "", `{"error":"unauthorized"}`, false, false, false, 401, 0},
		{"empty token", "admin_session", "", `{"error":"unauthorized"}`, false, false, false, 401, 0},
		{"short token", "admin_session", "abc", `{"error":"unauthorized"}`, false, false, false, 401, 0},
		{"unknown token", "admin_session", strings.Repeat("0", 64), `{"error":"unauthorized"}`, false, false, false, 401, 0},
		{"valid cookie", "admin_session", "", "downstream response", true, false, false, 202, 1},
		{"expired cookie", "admin_session", "", `{"error":"unauthorized"}`, true, true, false, 401, 0},
		{"database failure", "admin_session", "", `{"error":"internal_error"}`, true, false, true, 500, 0},
		{"wrong cookie name", "addmin_session", "", `{"error":"unauthorized"}`, true, false, false, 401, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := testApplication(t)
			token := tc.token
			if tc.create {
				var err error
				token, err = app.createAdminSession()
				if err != nil {
					t.Fatal(err)
				}
			}
			if tc.expired {
				if _, err := app.db.Exec("UPDATE admin_sessions SET expires_at=0"); err != nil {
					t.Fatal(err)
				}
			}
			if tc.closed {
				app.db.Close()
			}
			request := httptest.NewRequest(http.MethodPatch, "/api/learning-items/1/status", nil)
			if tc.cookieName != "" {
				request.AddCookie(&http.Cookie{Name: tc.cookieName, Value: token})
			}
			calls := 0
			next := func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r != request {
					t.Error("downstream did not receive original request")
				}
				w.WriteHeader(http.StatusAccepted)
				_, _ = w.Write([]byte("downstream response"))
			}
			w := httptest.NewRecorder()
			app.requireAdmin(next)(w, request)
			if w.Code != tc.status || calls != tc.calls || w.Body.String() != tc.response {
				t.Fatalf("status=%d calls=%d body=%s; want status=%d calls=%d body=%s", w.Code, calls, w.Body.String(), tc.status, tc.calls, tc.response)
			}
			if tc.calls == 0 && w.Header().Get("Content-Type") != "application/json" {
				t.Error("error response is not JSON")
			}
		})
	}
}
