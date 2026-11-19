package main

import (
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type githubTestTransport func(*http.Request) (*http.Response, error)

func (f githubTestTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestFetchGithubLogin(t *testing.T) {
	// 仅此串行测试替换默认传输，实际运行客户端但不向 GitHub 发送请求。
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	for _, tc := range []struct {
		name, status, body, login, errorText string
		code                                 int
	}{
		{"success", "200 OK", `{"data":{"viewer":{"login":"gulfcode-cn"}},"extensions":{}}`, "gulfcode-cn", "", 200},
		{"partial with errors", "200 OK", `{"data":{"viewer":{"login":"partial"}},"errors":[{"message":"first"},{"message":"second"}]}`, "", "first; second", 200},
		{"errors only", "200 OK", `{"errors":[{"message":"query rejected"}]}`, "", "query rejected", 200},
		{"no login", "200 OK", `{"data":{"viewer":null}}`, "", "missing the viewer login", 200},
		{"invalid JSON", "200 OK", "<html>", "", "decode GitHub response", 200},
		{"unauthorized", "401 Unauthorized", `{"message":"Bad credentials"}`, "", "401 Unauthorized; Bad credentials", 401},
		{"non-200 with errors", "403 Forbidden", `{"errors":[{"message":"denied"}]}`, "", "403 Forbidden; denied", 403},
		{"gateway HTML", "502 Bad Gateway", "<html>", "", "502 Bad Gateway", 502},
		{"network", "", "", "", "offline", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			http.DefaultTransport = githubTestTransport(func(r *http.Request) (*http.Response, error) {
				defer r.Body.Close()
				var payload struct {
					Query string `json:"query"`
				}
				if err := json.UnmarshalRead(r.Body, &payload); err != nil || payload.Query != "query { viewer { login } }" {
					t.Fatal("invalid viewer query")
				}
				if r.URL.String() != "https://api.github.com/graphql" || r.Method != "POST" ||
					r.Header.Get("Authorization") != "Bearer test" || r.Header.Get("Content-Type") != "application/json" {
					t.Fatal("unexpected GitHub request")
				}
				if tc.code == 0 {
					return nil, errors.New("offline")
				}
				return &http.Response{StatusCode: tc.code, Status: tc.status, Body: io.NopCloser(strings.NewReader(tc.body)), Header: make(http.Header)}, nil
			})
			login, err := fetchGithubLogin("test")
			if login != tc.login || (tc.errorText == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), tc.errorText)) {
				t.Fatalf("got login=%q err=%v, want login=%q error containing %q", login, err, tc.login, tc.errorText)
			}
		})
	}
}
