package main

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"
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

func TestFetchContributionCalendar(t *testing.T) {
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	from := time.Date(2026, 11, 8, 8, 0, 0, 0, time.FixedZone("UTC+8", 8*60*60))
	to := from.Add(7*24*time.Hour - time.Second)
	var days []string
	for i := range 7 {
		date := from.AddDate(0, 0, i).Format(time.DateOnly)
		days = append(days, fmt.Sprintf(`{"date":%q,"contributionCount":0,"contributionLevel":"NONE"}`, date))
	}
	data := `"data":{"user":{"login":"octocat","contributionsCollection":{"contributionCalendar":{"totalContributions":0,"weeks":[{"contributionDays":[` + strings.Join(days, ",") + `]}]}}}}`
	for _, tc := range []struct {
		name            string
		code            int
		body, wantError string
	}{
		{"zero contributions", 200, "{" + data + "}", ""},
		{"null user", 200, `{"data":{"user":null}}`, `missing user "octocat"`},
		{"errors with data", 200, "{" + data + `,"errors":[{"message":"first"},{"message":"second"}]}`, "first; second"},
		{"failed status with data", 503, "{" + data + "}", "503 Service Unavailable"},
		{"bad credentials", 401, `{"message":"Bad credentials"}`, "401 Unauthorized; Bad credentials"},
		{"gateway HTML", 502, "<html>", "502 Bad Gateway"},
		{"no weeks", 200, `{"data":{"user":{"login":"octocat","contributionsCollection":{"contributionCalendar":{"weeks":[]}}}}}`, "no weeks"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			http.DefaultTransport = githubTestTransport(func(r *http.Request) (*http.Response, error) {
				defer r.Body.Close()
				var payload struct {
					Query     string            `json:"query"`
					Variables map[string]string `json:"variables"`
				}
				if err := json.UnmarshalRead(r.Body, &payload); err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(payload.Query, "contributionCalendar") || payload.Variables["login"] != "octocat" ||
					payload.Variables["from"] != "2026-11-08T00:00:00Z" || payload.Variables["to"] != "2026-11-14T23:59:59Z" {
					t.Fatalf("unexpected query payload: %+v", payload)
				}
				return &http.Response{StatusCode: tc.code, Status: fmt.Sprintf("%d %s", tc.code, http.StatusText(tc.code)), Body: io.NopCloser(strings.NewReader(tc.body))}, nil
			})
			calendar, err := fetchContributionCalendar("test", "octocat", from, to)
			if tc.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantError) || len(calendar.ContributionWeeks) != 0 {
					t.Fatalf("got calendar=%+v err=%v, want error containing %q", calendar, err, tc.wantError)
				}
				return
			}
			if err != nil || calendar.TotalContributions != 0 || len(calendar.ContributionWeeks) != 1 || len(calendar.ContributionWeeks[0].ContributionDays) != 7 {
				t.Fatalf("unexpected calendar=%+v err=%v", calendar, err)
			}
			for i, day := range calendar.ContributionWeeks[0].ContributionDays {
				if day.Date != from.AddDate(0, 0, i).Format(time.DateOnly) || day.ContributionCount != 0 || day.ContributionLevel != "NONE" {
					t.Fatalf("unexpected day %d: %+v", i, day)
				}
			}
		})
	}
}

func TestSyncContributionCalendar(t *testing.T) {
	const login = "gulfcode-cn"
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	today := time.Now().UTC().Truncate(24 * time.Hour)
	initialDay := today.AddDate(0, 0, -14)
	initialFrom := initialDay.Add(20 * time.Hour).In(time.FixedZone("UTC+8", 8*60*60))
	lastDay := today.AddDate(0, 0, -7)
	for _, tc := range []struct {
		name, storedDate string
		wantFrom         time.Time
		wantError        string
	}{
		{"initial UTC midnight", "", initialDay, ""},
		{"resume after a week", lastDay.Format(time.DateOnly), lastDay, ""},
		{"upstream failure", lastDay.Format(time.DateOnly), lastDay, "offline"},
		{"invalid stored date", "invalid-date", time.Time{}, "parse last covered contribution date"},
		{"database failure", "", time.Time{}, "read last covered contribution date"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := testApplication(t)
			if tc.storedDate != "" {
				_, err := app.db.Exec("INSERT INTO contribution_calendar (login, covered_from, covered_through, synced_at) VALUES (?, ?, ?, 1)", login, initialDay.Format(time.DateOnly), tc.storedDate)
				if err != nil {
					t.Fatal(err)
				}
			}
			var endDate string
			if tc.name == "database failure" {
				if err := app.db.Close(); err != nil {
					t.Fatal(err)
				}
			}
			http.DefaultTransport = githubTestTransport(func(r *http.Request) (*http.Response, error) {
				defer r.Body.Close()
				if tc.wantFrom.IsZero() {
					t.Fatal("unexpected GitHub request")
				}
				var payload struct {
					Variables map[string]string `json:"variables"`
				}
				if err := json.UnmarshalRead(r.Body, &payload); err != nil {
					t.Fatal(err)
				}
				if got := payload.Variables["from"]; got != tc.wantFrom.Format(time.RFC3339) {
					t.Fatalf("request from=%s, want %s", got, tc.wantFrom)
				}
				to, err := time.Parse(time.RFC3339, payload.Variables["to"])
				if err != nil {
					t.Fatal(err)
				}
				endDate = to.Format(time.DateOnly)
				if tc.wantError == "offline" {
					return nil, errors.New("offline")
				}
				return zeroContributionResponse(tc.wantFrom, to), nil
			})
			err := app.syncContributionCalendar("test", login, initialFrom)
			if tc.wantError == "" && err != nil {
				t.Fatal(err)
			}
			if tc.wantError != "" && (err == nil || !strings.Contains(err.Error(), tc.wantError)) {
				t.Fatalf("got err=%v, want %q", err, tc.wantError)
			}
			if tc.name == "database failure" {
				return
			}
			var start, end string
			var synced int64
			if err := app.db.QueryRow("SELECT covered_from, covered_through, synced_at FROM contribution_calendar WHERE login = ?", login).Scan(&start, &end, &synced); err != nil {
				t.Fatal(err)
			}
			if start != initialDay.Format(time.DateOnly) {
				t.Fatalf("unexpected start %q", start)
			}
			if tc.wantError != "" {
				if end != tc.storedDate || synced != 1 {
					t.Fatal("failed sync changed the snapshot")
				}
			} else if end != endDate || synced == 1 {
				t.Fatal("sync did not save the requested range")
			}
		})
	}
}

func zeroContributionResponse(from, to time.Time) *http.Response {
	var days []string
	for day := from; !day.After(to); day = day.AddDate(0, 0, 1) {
		days = append(days, fmt.Sprintf(`{"date":%q,"contributionCount":0,"contributionLevel":"NONE"}`, day.Format(time.DateOnly)))
	}
	body := `{"data":{"user":{"login":"gulfcode-cn","contributionsCollection":{"contributionCalendar":{"weeks":[{"contributionDays":[` + strings.Join(days, ",") + `]}]}}}}}`
	return &http.Response{StatusCode: 200, Status: "200 OK", Body: io.NopCloser(strings.NewReader(body))}
}

func TestCalendarSyncRetriesPartialBackfillThenResumesDaily(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Date(2025, 11, 20, 12, 0, 0, 0, time.UTC)
		time.Sleep(time.Until(start))
		app := testApplication(t)
		const retry = 15 * time.Minute
		requests := []struct {
			wait     time.Duration
			from, to string
			offline  bool
		}{
			{0, "2025-10-17", "2025-11-17", false},
			{0, "2025-11-17", "2025-11-20", true},
			{retry, "2025-11-17", "2025-11-20", false},
			{24 * time.Hour, "2025-11-20", "2025-11-21", true},
			{retry, "2025-11-20", "2025-11-21", true},
			{retry, "2025-11-20", "2025-11-21", true},
			{retry, "2025-11-20", "2025-11-21", true},
			{retry, "2025-11-20", "2025-11-21", true},
		}
		count := 0
		previous := start
		original := http.DefaultTransport
		defer func() { http.DefaultTransport = original }()
		http.DefaultTransport = githubTestTransport(func(r *http.Request) (*http.Response, error) {
			defer r.Body.Close()
			if count >= len(requests) {
				t.Fatal("unexpected extra sync request")
			}
			want := requests[count]
			count++
			if wait := time.Since(previous); wait != want.wait {
				t.Fatalf("request %d waited %v, want %v", count, wait, want.wait)
			}
			previous = time.Now()
			var query struct {
				Variables struct {
					From time.Time `json:"from"`
					To   time.Time `json:"to"`
				} `json:"variables"`
			}
			if err := json.UnmarshalRead(r.Body, &query); err != nil {
				t.Fatal(err)
			}
			from, to := query.Variables.From, query.Variables.To
			if from.Format(time.DateOnly) != want.from || to.Format(time.DateOnly) != want.to {
				t.Fatalf("request %d covered %v to %v, want %s to %s", count, from, to, want.from, want.to)
			}
			if want.offline {
				return nil, errors.New("offline")
			}
			return zeroContributionResponse(from, to), nil
		})
		err := app.runCalendarSync("test", "gulfcode-cn")
		if err == nil || count != len(requests) || !time.Now().Equal(previous) {
			t.Fatalf("stopped after %d requests with delay %v and error %v", count, time.Since(previous), err)
		}
	})
}
