package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func friendApplicationRequest(peer, site string) *http.Request {
	body := fmt.Sprintf(`{"name":"%[1]s","url":"https://%[1]s.example/","friend_url":"https://%[1]s.example/links"}`, site)
	r := httptest.NewRequest(http.MethodPost, "/api/friend-applications", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.RemoteAddr = peer
	return r
}

func TestFriendApplicationSecretAndPeer(t *testing.T) {
	app := testApplication(t)
	mux := app.routes()
	unavailable := func(peer string) {
		t.Helper()
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, friendApplicationRequest(peer, "paper"))
		if w.Code != 503 || w.Body.String() != `{"error":"applications_unavailable"}` {
			t.Fatalf("expected applications to be paused, got %d %s", w.Code, w.Body)
		}
	}
	valid := strings.Repeat("ab", 32)
	// 即使错误出现在完整的 32 字节之后，也不能用已解码的前缀。
	for _, value := range []string{"", "ab", "zz", valid + "ab", valid + "x"} {
		t.Setenv("BLOG_FRIEND_IP_SECRET", value)
		app.friendIPSecret = loadFriendIPSecret()
		unavailable("192.0.2.1:1000")
	}
	getResponse(t, app, "/api/friends", 200)
	t.Setenv("BLOG_FRIEND_IP_SECRET", valid)
	app.friendIPSecret = loadFriendIPSecret()
	unavailable("bad address")
	if links, err := app.getAllFriendLinks(""); err != nil || len(links) != 0 {
		t.Fatalf("paused applications left %d rows, err=%v", len(links), err)
	}

	mac := hmac.New(sha256.New, bytes.Repeat([]byte{0xab}, 32))
	mac.Write([]byte{192, 0, 2, 1})
	for _, peer := range []string{"192.0.2.1:1000", "[::ffff:192.0.2.1]:2000"} {
		r := friendApplicationRequest(peer, "paper")
		r.Header.Set("X-Forwarded-For", "192.0.2.2")
		got, err := app.friendIPKey(r)
		if err != nil || !bytes.Equal(got, mac.Sum(nil)) {
			t.Fatalf("unexpected IP key for %s, err=%v", peer, err)
		}
	}
}

func TestFriendApplicationRoute(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		app := testApplication(t)
		app.friendIPSecret = bytes.Repeat([]byte{1}, 32)
		mux := app.routes()
		token, err := app.createAdminSession()
		if err != nil {
			t.Fatal(err)
		}
		const received = `{"result":"received"}`
		const pending = `{"error":"ip_pending"}`
		const full = `{"error":"applications_unavailable"}`
		post := func(peer, site string, status int, body string) {
			t.Helper()
			r := friendApplicationRequest(peer, site)
			// 带有效管理员会话也只能创建待审记录。
			r.AddCookie(&http.Cookie{Name: "admin_session", Value: token})
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, r)
			if w.Code != status || w.Body.String() != body || w.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("application for %s: got %d %s, want %d %s", site, w.Code, w.Body, status, body)
			}
		}
		if err := app.adminInsertFriendLink(testPreparedFriendLink("Published", "https://old.example/", "old.example")); err != nil {
			t.Fatal(err)
		}
		first := time.Now().Unix()
		post("192.0.2.1:10", "paper", 202, received)
		time.Sleep(time.Second)
		post("192.0.2.1:11", "paper", 429, pending)
		post("192.0.2.1:12", "other", 429, pending)
		post("192.0.2.2:10", "PAPER", 202, received)
		post("192.0.2.2:10", "old", 202, received)
		post("192.0.2.2:10", "other", 202, received)
		post("[2001:db8::3]:10", "third", 202, received)
		post("192.0.2.2:10", "fourth", 429, pending)
		post("192.0.2.4:10", "old", 503, full)
		post("192.0.2.4:10", "fourth", 503, full)

		app.db.SetMaxIdleConns(0)
		links, err := app.getAllFriendLinks("pending")
		if err != nil || len(links) != 3 || links[2].Name != "paper" || links[2].Source != "visitor" ||
			links[2].Version != 1 || links[2].CreatedAt.Unix() != first || links[2].UpdatedAt.Unix() != first {
			t.Fatalf("pending links after reconnect: %+v, err=%v", links, err)
		}
		if public, err := app.readPublicFriendLinks(); err != nil || len(public) != 1 || public[0].Name != "Published" {
			t.Fatalf("public links: %+v, err=%v", public, err)
		}

		time.Sleep(7*24*time.Hour - 2*time.Second)
		post("192.0.2.1:10", "paper", 429, pending)
		time.Sleep(time.Second)
		post("192.0.2.1:10", "paper", 202, received)
		after, err := app.getAllFriendLinks("pending")
		if err != nil || len(after) != 3 || after[0].ID <= links[0].ID || after[0].Name != "paper" {
			t.Fatalf("replacement at expiry: %+v, err=%v", after, err)
		}
	})
}

func TestConcurrentFriendApplications(t *testing.T) {
	for _, tc := range []struct {
		name, secondPeer, secondSite string
		initial, secondStatus        int
	}{
		{"same IP", "192.0.2.1:11", "b", 0, 429},
		{"same site", "192.0.2.2:10", "a", 0, 202},
		{"last slot", "192.0.2.2:10", "b", 2, 503},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := testApplication(t)
			app.db.SetMaxOpenConns(2)
			app.friendIPSecret = bytes.Repeat([]byte{1}, 32)
			mux := app.routes()
			post := func(peer, site string) int {
				w := httptest.NewRecorder()
				mux.ServeHTTP(w, friendApplicationRequest(peer, site))
				return w.Code
			}
			for i := range tc.initial {
				if post(fmt.Sprintf("192.0.2.%d:10", 10+i), fmt.Sprintf("old%d", i)) != 202 {
					t.Fatal("could not fill initial slots")
				}
			}
			start := make(chan struct{})
			result := make(chan int, 2)
			submit := func(peer, site string) {
				<-start
				result <- post(peer, site)
			}
			go submit("192.0.2.1:10", "a")
			go submit(tc.secondPeer, tc.secondSite)
			close(start)
			codes := []int{<-result, <-result}
			slices.Sort(codes)
			if codes[0] != 202 || codes[1] != tc.secondStatus {
				t.Fatalf("unexpected concurrent responses: %v", codes)
			}
			links, err := app.getAllFriendLinks("pending")
			if err != nil || len(links) != tc.initial+1 {
				t.Fatalf("pending count=%d, err=%v", len(links), err)
			}
		})
	}
}
