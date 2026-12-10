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

func TestOverlappingRepositorySyncKeepsNewerSnapshot(t *testing.T) {
	app := testApplication(t)
	firstFetch, releaseFirst := make(chan struct{}), make(chan struct{})
	original := http.DefaultTransport
	defer func() { http.DefaultTransport = original }()
	calls := 0
	http.DefaultTransport = githubTestTransport(func(*http.Request) (*http.Response, error) {
		calls++
		body := `[{"id":17,"name":"new-repo"}]`
		if calls == 1 {
			close(firstFetch)
			<-releaseFirst
			body = "[]"
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	results := make(chan error, 2)
	go func() { results <- app.syncRepositories("gulfcode-cn") }()
	<-firstFetch
	// 第一次抓取还未返回，此时第二次同步必须等待。
	if app.repositorySyncMu.TryLock() {
		app.repositorySyncMu.Unlock()
		t.Error("a second sync could acquire the lock during the first fetch")
	}
	go func() { results <- app.syncRepositories("gulfcode-cn") }()
	close(releaseFirst)
	for range 2 {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	var name string
	if err := app.db.QueryRow("SELECT name FROM repository WHERE id = 17").Scan(&name); err != nil || name != "new-repo" {
		t.Fatalf("newer snapshot lost: name=%q err=%v", name, err)
	}
}

func TestFetchGithubRepositories(t *testing.T) {
	const first = "https://api.github.com/users/example/repos?type=owner&per_page=100"
	const second = "https://api.github.com/users/example/repos?per_page=100&type=owner&page=2"
	next := []string{`<` + first + `>; rel="first"`, `<` + second + `>; rel="next", <` + second + `>; rel="last"`}
	prev := []string{`<` + first + `>; rel="prev"`}
	var entries []string
	for id := 1; id <= 100; id++ {
		entries = append(entries, fmt.Sprintf(`{"id":%d}`, id))
	}
	hundred := "[" + strings.Join(entries, ",") + "]"
	type page struct {
		url    string
		status int
		body   string
		links  []string
	}
	full := page{first, 200, hundred, next}
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	for _, tc := range []struct {
		name      string
		pages     []page
		wantCount int
		wantError string
	}{
		{"empty array", []page{{first, 200, "[]", nil}}, 0, ""},
		{"exactly one hundred", []page{{first, 200, hundred, nil}}, 100, ""},
		{"one hundred and one", []page{full, {second, 200, `[{"id":101}]`, prev}}, 101, ""},
		{"second page unavailable", []page{full, {second, 502, "Bad Gateway", nil}}, 0, "HTTP 502"},
		{"second page null", []page{full, {second, 200, "null", nil}}, 0, "list is null"},
		{"second page malformed", []page{full, {second, 200, "{", nil}}, 0, "decode GitHub response"},
		{"repeated next URL", []page{{first, 200, hundred, []string{`<` + first + `>; rel="next"`}}}, 0, "repeated URL"},
		{"unexpected next host", []page{{first, 200, hundred, []string{`<https://example.com/repos>; rel="next"`}}}, 0, "pagination URL"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			http.DefaultTransport = githubTestTransport(func(r *http.Request) (*http.Response, error) {
				if calls >= len(tc.pages) {
					t.Fatalf("unexpected extra request: %s", r.URL)
				}
				p := tc.pages[calls]
				calls++
				if r.Method != http.MethodGet || r.URL.String() != p.url {
					t.Fatalf("got %s %s, want GET %s", r.Method, r.URL, p.url)
				}
				return &http.Response{
					StatusCode: p.status, Status: fmt.Sprintf("%d %s", p.status, http.StatusText(p.status)),
					Header: http.Header{"Link": p.links}, Body: io.NopCloser(strings.NewReader(p.body)),
				}, nil
			})
			repos, err := fetchGithubRepositories("example")
			if calls != len(tc.pages) {
				t.Fatalf("made %d requests, want %d", calls, len(tc.pages))
			}
			if tc.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantError) || repos != nil {
					t.Fatalf("got %d repositories and error %v, want nil and %q", len(repos), err, tc.wantError)
				}
				return
			}
			if err != nil || repos == nil || len(repos) != tc.wantCount {
				t.Fatalf("got %d repositories and error %v, want %d", len(repos), err, tc.wantCount)
			}
			for i, repo := range repos {
				if repo.ID != int64(i+1) {
					t.Fatalf("repository %d has ID %d", i, repo.ID)
				}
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
	zone := time.FixedZone("UTC+8", 8*60*60)
	from := time.Date(2025, 10, 18, 1, 0, 0, 0, zone)
	to := time.Date(2025, 11, 20, 20, 0, 0, 0, zone)
	requests := [][2]string{
		{"2025-10-17T00:00:00Z", "2025-11-16T23:59:59Z"},
		{"2025-11-17T00:00:00Z", "2025-11-20T12:00:00Z"},
	}
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	for _, tc := range []struct {
		name    string
		stored  bool
		offline bool
	}{
		{name: "initial UTC coverage"},
		{name: "update old contribution counts", stored: true},
		{name: "failed last request preserves old snapshot", stored: true, offline: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := testApplication(t)
			if tc.stored {
				_, err := app.db.Exec(`
					INSERT INTO contribution_calendar VALUES (?, '2025-10-17', '2025-11-19', 1);
					INSERT INTO day VALUES (?, '2025-10-18', 2, 'FIRST_QUARTILE');
				`, login, login)
				if err != nil {
					t.Fatal(err)
				}
			}
			calls := 0
			http.DefaultTransport = githubTestTransport(func(r *http.Request) (*http.Response, error) {
				start, end := readContributionRequest(t, r)
				if calls >= len(requests) {
					t.Fatalf("unexpected extra contribution request: %v to %v", start, end)
				}
				if got := [2]string{start.Format(time.RFC3339), end.Format(time.RFC3339)}; got != requests[calls] {
					t.Fatalf("request %d: got %v, want %v", calls, got, requests[calls])
				}
				calls++
				if tc.offline && calls == len(requests) {
					return nil, errors.New("offline")
				}
				// GitHub removed the contribution on the 18th and added three on the 20th.
				return contributionResponse(t, start, end, map[string]int{"2025-10-20": 3}), nil
			})

			err := app.syncContributionCalendar("test", login, from, to)
			if calls != len(requests) {
				t.Fatalf("made %d contribution requests, want %d", calls, len(requests))
			}
			if tc.offline {
				if err == nil || !strings.Contains(err.Error(), "offline") {
					t.Fatalf("expected failed fetch, got %v", err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			meta, days, err := app.readContributions(login)
			if err != nil {
				t.Fatal(err)
			}
			if tc.offline {
				want := ContributionDay{"2025-10-18", 2, "FIRST_QUARTILE"}
				if meta.CoveredFrom != "2025-10-17" || meta.CoveredThrough != "2025-11-19" ||
					meta.SyncedAt.Unix() != 1 || len(days) != 1 || days[0] != want {
					t.Fatalf("failed sync changed the snapshot: %+v, %+v", meta, days)
				}
				return
			}
			want := ContributionDay{"2025-10-20", 3, "FIRST_QUARTILE"}
			if meta.CoveredFrom != "2025-10-17" || meta.CoveredThrough != "2025-11-20" ||
				meta.SyncedAt.Unix() == 1 || len(days) != 1 || days[0] != want {
				t.Fatalf("unexpected refreshed snapshot: %+v, %+v", meta, days)
			}
		})
	}
}

func readContributionRequest(t *testing.T, r *http.Request) (time.Time, time.Time) {
	t.Helper()
	defer r.Body.Close()
	var query struct {
		Variables struct {
			From time.Time `json:"from"`
			To   time.Time `json:"to"`
		} `json:"variables"`
	}
	if err := json.UnmarshalRead(r.Body, &query); err != nil {
		t.Fatal(err)
	}
	return query.Variables.From, query.Variables.To
}

func contributionResponse(t *testing.T, from, to time.Time, counts map[string]int) *http.Response {
	t.Helper()
	var days []ContributionDay
	total := 0
	for date := from; !date.After(to); date = date.AddDate(0, 0, 1) {
		key := date.Format(time.DateOnly)
		count := counts[key]
		level := "NONE"
		if count > 0 {
			level = "FIRST_QUARTILE"
		}
		total += count
		days = append(days, ContributionDay{key, count, level})
	}
	calendar := ContributionCalendar{
		TotalContributions: total,
		ContributionWeeks:  []ContributionWeek{{ContributionDays: days}},
	}
	payload := jsonData{Data: Data{User: &User{
		Login:                   "gulfcode-cn",
		ContributionsCollection: ContributionsCollection{ContributionCalendar: calendar},
	}}}
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	return &http.Response{StatusCode: http.StatusOK, Status: "200 OK", Body: io.NopCloser(strings.NewReader(string(body)))}
}

func TestCalendarSyncRetriesFullHistoryThenResumesDaily(t *testing.T) {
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
			{0, "2025-10-17", "2025-11-16", false},
			{0, "2025-11-17", "2025-11-20", true},
			{retry, "2025-10-17", "2025-11-16", false},
			{0, "2025-11-17", "2025-11-20", false},
			{24 * time.Hour, "2025-10-17", "2025-11-16", true},
			{retry, "2025-10-17", "2025-11-16", true},
			{retry, "2025-10-17", "2025-11-16", true},
			{retry, "2025-10-17", "2025-11-16", true},
			{retry, "2025-10-17", "2025-11-16", true},
		}
		count := 0
		previous := start
		original := http.DefaultTransport
		defer func() { http.DefaultTransport = original }()
		http.DefaultTransport = githubTestTransport(func(r *http.Request) (*http.Response, error) {
			from, to := readContributionRequest(t, r)
			if count >= len(requests) {
				t.Fatal("unexpected extra sync request")
			}
			want := requests[count]
			count++
			if wait := time.Since(previous); wait != want.wait {
				t.Fatalf("request %d waited %v, want %v", count, wait, want.wait)
			}
			previous = time.Now()
			if from.Format(time.DateOnly) != want.from || to.Format(time.DateOnly) != want.to {
				t.Fatalf("request %d covered %v to %v, want %s to %s", count, from, to, want.from, want.to)
			}
			if want.offline {
				return nil, errors.New("offline")
			}
			return contributionResponse(t, from, to, nil), nil
		})
		err := app.runCalendarSync("test", "gulfcode-cn")
		if err == nil || count != len(requests) || !time.Now().Equal(previous) {
			t.Fatalf("stopped after %d requests with delay %v and error %v", count, time.Since(previous), err)
		}
		meta, _, err := app.readContributions("gulfcode-cn")
		if err != nil {
			t.Fatal(err)
		}
		if meta.CoveredThrough != "2025-11-20" || !meta.SyncedAt.Equal(start.Add(retry)) {
			t.Fatalf("unexpected snapshot after retries: %+v", meta)
		}
	})
}
