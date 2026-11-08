package main

import (
	"bytes"
	"database/sql"
	"encoding/json/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/argon2"
)

func TestPasswordRecordVerification(t *testing.T) {
	// 固定样例只用于测试，不是站点管理员凭证。
	record := passwordRecord{Salt: []byte("0123456789abcdef"), Time: 2, Memory: 19 * 1024, Threads: 1}
	record.Hash = argon2.IDKey([]byte("test-only-password"), record.Salt, record.Time, record.Memory, record.Threads, 32)
	data, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "password.json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadPasswordRecord(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, input := range []string{"test-only-password", "wrong-password", ""} {
		if got := verifyPassword(input, loaded); got != (input == "test-only-password") {
			t.Fatal("password verification returned an unexpected result")
		}
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, after) {
		t.Fatal("verification changed the password file")
	}
	for name, body := range map[string][]byte{
		"malformed":      []byte(`{`),
		"missing fields": []byte(`{}`),
		"null":           []byte(`null`),
		"unknown field":  bytes.Replace(data, []byte(`"time":2`), []byte(`"time":2,"extra":1`), 1),
		"invalid cost":   bytes.Replace(data, []byte(`"time":2`), []byte(`"time":0`), 1),
		"short salt":     bytes.Replace(data, []byte(`"salt":"MDEyMzQ1Njc4OWFiY2RlZg=="`), []byte(`"salt":"YQ=="`), 1),
	} {
		t.Run(name, func(t *testing.T) {
			if err := os.WriteFile(path, body, 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := loadPasswordRecord(path); err == nil {
				t.Fatal("invalid record accepted")
			}
		})
	}
	if _, err := loadPasswordRecord(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Fatal("missing password file accepted")
	}
}

func TestStartupRejectsMissingOrInvalidPasswordRecord(t *testing.T) {
	// 只创建临时数据库；run 应在读取密码失败时返回，不进入监听。
	t.Chdir(t.TempDir())
	if err := os.Mkdir("data", 0o700); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", "data/blog.db")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if err := run(); err == nil || !strings.Contains(err.Error(), "read file") {
		t.Fatalf("missing record: %v", err)
	}
	if err := os.WriteFile("data/admin-password.json", []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run(); err == nil || !strings.Contains(err.Error(), "invalid password record") {
		t.Fatalf("invalid record: %v", err)
	}
}

func TestInitPasswordCreatesUsableRecordWithoutOverwriting(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir("data", 0o700); err != nil {
		t.Fatal(err)
	}
	if !initPassword("test-only-password") {
		t.Fatal("password initialization failed")
	}
	const path = "data/admin-password.json"
	record, err := loadPasswordRecord(path)
	if err != nil {
		t.Fatal(err)
	}
	if !verifyPassword("test-only-password", record) || verifyPassword("wrong-password", record) {
		t.Fatal("initialized record did not verify passwords correctly")
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("password file permissions: %o", info.Mode().Perm())
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if initPassword("different-test-password") {
		t.Fatal("initialization accepted an existing file")
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("existing password record was changed")
	}
}

func TestInitPasswordRejectsEmptyInputAndMissingDirectory(t *testing.T) {
	for _, input := range []string{"", "test-only-password"} {
		t.Run(input, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if input == "" {
				if err := os.Mkdir("data", 0o700); err != nil {
					t.Fatal(err)
				}
			}
			if initPassword(input) {
				t.Fatal("invalid initialization reported success")
			}
			if _, err := os.Stat("data/admin-password.json"); !os.IsNotExist(err) {
				t.Fatalf("unexpected password file: %v", err)
			}
		})
	}
}
