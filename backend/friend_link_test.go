package main

import (
	"encoding/json/v2"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func friendLinkRequest(body string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json; charset=UTF-8")
	return r
}

func wantInvalidFriendField(t *testing.T, err error, field string) {
	t.Helper()
	var invalid *friendLinkValidationError
	if !errors.As(err, &invalid) || invalid.Field != field {
		t.Fatalf("expected invalid field %q, got %v", field, err)
	}
}

func TestFriendLinkInputToPublicList(t *testing.T) {
	app := testApplication(t)
	const body = `{"name":"　纸船  ","url":" https://Paper.example:443/blog/ ","friend_url":"  ","icon_url":"　"}`
	link, err := readFriendLinkInput(httptest.NewRecorder(), friendLinkRequest(body))
	if err != nil {
		t.Fatal(err)
	}
	want := publicFriendLink{Name: "纸船", URL: "https://Paper.example:443/blog/"}
	if link.Input.publicFriendLink != want || link.Input.FriendURL != nil || link.NeedsHostReview || link.SiteKey != "paper.example/blog" {
		t.Fatalf("prepared link: %+v", link)
	}
	if err := app.adminInsertFriendLink(link.Input, link.SiteKey); err != nil {
		t.Fatal(err)
	}
	other, err := readFriendLinkInput(httptest.NewRecorder(), friendLinkRequest(`{"name":"换名","url":"https://paper.example/blog"}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := app.adminInsertFriendLink(other.Input, other.SiteKey); err == nil {
		t.Fatal("accepted a duplicate after normalization")
	}
	app.db.SetMaxIdleConns(0)
	w := getResponse(t, app, "/api/friends", http.StatusOK)
	var got []publicFriendLink
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || !reflect.DeepEqual(got, []publicFriendLink{want}) {
		t.Fatalf("public links: %s, err=%v", w.Body, err)
	}
}

func TestFriendLinkApplication(t *testing.T) {
	for _, optional := range []string{"", `,"friend_url":null,"icon_url":null`, `,"friend_url":"　 "`} {
		body := `{"name":"纸船","url":"https://paper.example"` + optional + "}"
		got, err := readFriendLinkInput(httptest.NewRecorder(), friendLinkRequest(body))
		if err != nil || got.Input.FriendURL != nil || got.Input.IconURL != nil {
			t.Fatalf("optional fields: %+v, err=%v", got, err)
		}
		_, err = readFriendApplication(httptest.NewRecorder(), friendLinkRequest(body))
		wantInvalidFriendField(t, err, "friend_url")
	}
	for _, tc := range []struct {
		page   string
		review bool
	}{
		{"https://例子.测试/", false},
		{"https://XN--FSQU00A.xn--0zwm56d.:443/links?q=1#friend", false},
		{"https://links.例子.测试/", true},
		{"https://例子.测试.other.example/", true},
	} {
		body := `{"name":" <纸船> ","url":"https://例子.测试/","friend_url":" ` + tc.page + ` ","icon_url":" https://cdn.example/i?v=1 "}`
		got, err := readFriendApplication(httptest.NewRecorder(), friendLinkRequest(body))
		if err != nil || got.NeedsHostReview != tc.review || got.Input.Name != "<纸船>" ||
			got.Input.FriendURL == nil || *got.Input.FriendURL != tc.page ||
			got.Input.IconURL == nil || *got.Input.IconURL != "https://cdn.example/i?v=1" {
			t.Errorf("page %q: %+v, err=%v", tc.page, got, err)
		}
	}
}

func TestFriendLinkSiteKey(t *testing.T) {
	for raw, want := range map[string]string{
		"HTTPS://Paper.example:443/blog/":  "paper.example/blog",
		"https://paper.example/blog":       "paper.example/blog",
		"https://paper.example/Blog///":    "paper.example/Blog",
		"https://paper.example/notes/":     "paper.example/notes",
		"https://paper.example.":           "paper.example",
		"https://paper.example/":           "paper.example",
		"https://paper.example/A%2FB/":     "paper.example/A%2FB",
		"https://paper.example/A/B/":       "paper.example/A/B",
		"https://paper.example/纸%2F船/":     "paper.example/%E7%BA%B8%2F%E8%88%B9",
		"https://例子。测试/":                   "xn--fsqu00a.xn--0zwm56d",
		"https://xn--fsqu00a.xn--0zwm56d/": "xn--fsqu00a.xn--0zwm56d",
	} {
		got, err := prepareFriendLink(friendLinkImport{publicFriendLink: publicFriendLink{Name: "纸船", URL: raw}})
		if err != nil || got.SiteKey != want || got.Input.URL != raw {
			t.Errorf("%q: key=%q, URL=%q, err=%v, want key %q", raw, got.SiteKey, got.Input.URL, err, want)
		}
	}
}

func TestFriendLinkInvalidURLs(t *testing.T) {
	for _, raw := range []string{
		"", " /links ", "//a.example", "http://a.example", "javascript:alert(1)", "https:///links",
		"https://@a.example", "https://u:p@a.example", "https://a.example:", "https://a.example:8080",
		"https://a.example:bad", "https://a.example:443:443/", "https://[a.example]/",
		"https://localhost", "https://a.Localhost.", "https://intranet", "https://127.0.0.1",
		"https://127.1/", "https://0x7f.0x01/", "https://2130706433", "https://１２７。０。０。１./",
		"https://[::1]/", "https://[::ffff:127.0.0.1]:443/", "https://.a.example", "https://a.example..",
		"https://a..example", "https://a_b.example", "https://-a.example", "https://a-.example",
		"https://" + strings.Repeat("a", 64) + ".example", "https://" + strings.Repeat("abc.", 62) + "example",
		"https://a.example/bad path", "https://a.example/\\x", "https://a.example/%5c",
		"https://a.example/%", "https://a.example/%0d", "https://a.example/?", "https://a.example/#",
		"https://a.example/?q=1", "https://a.example/#links", "https://a.example/\n", "\thttps://a.example",
	} {
		t.Run(raw, func(t *testing.T) {
			_, err := prepareFriendLink(friendLinkImport{publicFriendLink: publicFriendLink{Name: "纸船", URL: raw}})
			wantInvalidFriendField(t, err, "url")
		})
	}
}

func TestFriendLinkFieldLimits(t *testing.T) {
	const prefix = "https://paper.example/船"
	address := prefix + strings.Repeat("a", 2048-len(prefix))
	name := strings.Repeat("纸🚢", 15)
	input := friendLinkImport{
		publicFriendLink: publicFriendLink{Name: " " + name + "　", URL: address, IconURL: &address},
		FriendURL:        &address,
	}
	if got, err := prepareFriendLink(input); err != nil || got.Input.Name != name {
		t.Fatalf("boundary input: name=%q, err=%v", got.Input.Name, err)
	}
	for _, value := range []string{"", "　 ", name + "船", "纸\x00船", "纸\u0085船", "\xff"} {
		bad := input
		bad.Name = value
		_, err := prepareFriendLink(bad)
		wantInvalidFriendField(t, err, "name")
	}
	for _, value := range []string{address + "a", "http://a.example", "https://a.example/?q=%zz", "https://a.example/\t"} {
		bad := input
		bad.URL = value
		_, err := prepareFriendLink(bad)
		wantInvalidFriendField(t, err, "url")
		bad = input
		bad.FriendURL = &value
		_, err = prepareFriendLink(bad)
		wantInvalidFriendField(t, err, "friend_url")
		bad = input
		bad.IconURL = &value
		_, err = prepareFriendLink(bad)
		wantInvalidFriendField(t, err, "icon_url")
	}
}

func TestFriendLinkRequestShape(t *testing.T) {
	const valid = `{"name":"纸船","url":"https://paper.example"}`
	for _, body := range []string{
		"", "{", "null", "[]", valid + "{}", strings.Replace(valid, "纸船", "\xff", 1),
	} {
		_, err := readFriendLinkInput(httptest.NewRecorder(), friendLinkRequest(body))
		wantInvalidFriendField(t, err, "$")
	}
	for _, extra := range []string{
		`"name":"second"`, `"\u006eame":"second"`, `"Name":"other"`,
		`"source":"admin"`, `"status":"approved"`, `"id":1`, `"site_key":"override"`, `"pending_ip_key":null`,
	} {
		body := strings.TrimSuffix(valid, "}") + "," + extra + "}"
		_, err := readFriendLinkInput(httptest.NewRecorder(), friendLinkRequest(body))
		wantInvalidFriendField(t, err, "$")
	}
	for body, field := range map[string]string{
		`{"url":"https://paper.example"}`:                             "name",
		`{"name":null,"url":"https://paper.example"}`:                 "name",
		`{"name":"纸船\n","url":"https://paper.example"}`:               "name",
		`{"name":42,"url":"https://paper.example"}`:                   "name",
		`{"name":"纸船"}`:                                               "url",
		`{"name":"纸船","url":null}`:                                    "url",
		`{"name":"纸船","url":true}`:                                    "url",
		`{"name":"纸船","url":"https://paper.example","friend_url":{}}`: "friend_url",
		`{"name":"纸船","url":"https://paper.example","icon_url":[]}`:   "icon_url",
	} {
		_, err := readFriendLinkInput(httptest.NewRecorder(), friendLinkRequest(body))
		wantInvalidFriendField(t, err, field)
	}
}

func TestFriendLinkRequestLimits(t *testing.T) {
	const valid = `{"name":"纸船","url":"https://paper.example"}`
	for _, contentType := range []string{"", "text/plain", "application/json; charset=gbk", "application/json; bad"} {
		r := friendLinkRequest(valid)
		r.Header.Set("Content-Type", contentType)
		if _, err := readFriendLinkInput(httptest.NewRecorder(), r); !errors.Is(err, errUnsupportedMediaType) {
			t.Errorf("Content-Type %q: %v", contentType, err)
		}
	}
	duplicate := friendLinkRequest(valid)
	duplicate.Header.Add("Content-Type", "text/plain")
	if _, err := readFriendLinkInput(httptest.NewRecorder(), duplicate); !errors.Is(err, errUnsupportedMediaType) {
		t.Errorf("duplicate Content-Type: %v", err)
	}
	full := valid + strings.Repeat(" ", 8192-len(valid))
	if _, err := readFriendLinkInput(httptest.NewRecorder(), friendLinkRequest(full)); err != nil {
		t.Fatal(err)
	}
	// 即使没有 Content-Length 且正文并非合法 JSON，也应在解析前报告超限。
	r := friendLinkRequest(full + "{")
	r.ContentLength = -1
	_, err := readFriendLinkInput(httptest.NewRecorder(), r)
	var tooLarge *http.MaxBytesError
	if !errors.As(err, &tooLarge) || tooLarge.Limit != 8192 {
		t.Fatalf("oversized body: %v", err)
	}
}
