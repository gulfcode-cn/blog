package main

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
	"time"
)

func TestValidateAdminSession(t *testing.T) {
	// 固定样例让“WHERE token_hash”误写也能稳定被未知 token 用例捕获。
	known := strings.Repeat("1", 64)
	for _, tc := range []struct {
		name, token                        string
		expires                            int64
		insert, closed, wantValid, wantErr bool
	}{
		{"valid", known, time.Now().Add(time.Hour).Unix(), true, false, true, false},
		{"unknown with existing session", strings.Repeat("2", 64), time.Now().Add(time.Hour).Unix(), true, false, false, false},
		{"empty", "", 0, false, false, false, false},
		{"short", "abc", 0, false, false, false, false},
		{"long", strings.Repeat("1", 65), 0, false, false, false, false},
		{"no records", known, 0, false, false, false, false},
		{"expired", known, time.Now().Add(-time.Hour).Unix(), true, false, false, false},
		{"expires now", known, time.Now().Unix(), true, false, false, false},
		{"closed database", known, 0, false, true, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := testApplication(t)
			if tc.insert {
				sum := sha256.Sum256([]byte(known))
				if _, err := app.db.Exec("INSERT INTO admin_sessions(token_hash, expires_at) VALUES (?, ?)", hex.EncodeToString(sum[:]), tc.expires); err != nil {
					t.Fatal(err)
				}
			}
			if tc.closed {
				app.db.Close()
			}
			valid, err := app.validateAdminSession(tc.token)
			if valid != tc.wantValid || (err != nil) != tc.wantErr {
				t.Errorf("valid=%t err=%v; want valid=%t hasError=%t", valid, err, tc.wantValid, tc.wantErr)
			}
			if tc.closed && (err == nil || !strings.Contains(err.Error(), "database is closed")) {
				t.Errorf("database error lost: %v", err)
			}
		})
	}
}

func TestCreatedAdminSessionIsValid(t *testing.T) {
	app := testApplication(t)
	token, err := app.createAdminSession()
	if err != nil {
		t.Fatal(err)
	}
	if valid, err := app.validateAdminSession(token); err != nil || !valid {
		t.Fatalf("new session: valid=%t err=%v", valid, err)
	}
}
