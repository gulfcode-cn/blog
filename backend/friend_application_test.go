package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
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

func TestFriendIPProxyConfig(t *testing.T) {
	t.Setenv("BLOG_FRIEND_IP_SECRET", strings.Repeat("ab", friendIPSecretBytes))
	for _, tc := range []struct {
		value          string
		proxy, enabled bool
	}{
		{"false", false, true},
		{"0", false, true},
		{"true", true, true},
		{"1", true, true},
		{"", false, false},
		{"typo", false, false},
	} {
		t.Setenv("BLOG_TRUST_PROXY", tc.value)
		secret, proxy := loadFriendIPConfig()
		enabled := len(secret) == friendIPSecretBytes
		if proxy != tc.proxy || enabled != tc.enabled {
			t.Fatalf("BLOG_TRUST_PROXY=%q: proxy=%t, enabled=%t", tc.value, proxy, enabled)
		}
	}
	// 显式空值是配置错误，完全未设置时才使用默认值。
	if err := os.Unsetenv("BLOG_TRUST_PROXY"); err != nil {
		t.Fatal(err)
	}
	if secret, proxy := loadFriendIPConfig(); proxy || len(secret) != friendIPSecretBytes {
		t.Fatal("expected direct connections by default")
	}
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

func TestFriendApplicationTrustedProxy(t *testing.T) {
	app := testApplication(t)
	app.friendIPSecret = bytes.Repeat([]byte{1}, friendIPSecretBytes)
	app.trustProxy = true
	mux := app.routes()
	post := func(peer, site string, want int, forwarded ...string) {
		t.Helper()
		r := friendApplicationRequest(peer, site)
		for _, value := range forwarded {
			r.Header.Add("X-Forwarded-For", value)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != want || (want == 503 && w.Body.String() != `{"error":"applications_unavailable"}`) {
			t.Fatalf("peer=%s forwarded=%q: got %d %s, want %d", peer, forwarded, w.Code, w.Body, want)
		}
	}
	const proxy = "127.0.0.1:1234"
	post("127.0.0.2:1234", "paper", 503, "192.0.2.1")
	post("[::ffff:127.0.0.1%eth0]:1234", "paper", 503, "192.0.2.1")
	post(proxy, "paper", 503)
	post(proxy, "paper", 503, "192.0.2.1", "192.0.2.2")
	for _, value := range []string{"", "invalid", "192.0.2.1, 192.0.2.2", "192.0.2.1:1234", "2001:db8::1%eth0", "::ffff:192.0.2.1%eth0"} {
		post(proxy, "paper", 503, value)
	}
	if links, err := app.getAllFriendLinks(""); err != nil || len(links) != 0 {
		t.Fatalf("invalid proxy requests left %d rows, err=%v", len(links), err)
	}

	post(proxy, "paper", 202, "192.0.2.1")
	post(proxy, "other", 202, "2001:db8::2")
	post("[::ffff:127.0.0.1]:4321", "third", 429, "::ffff:192.0.2.1")
	// 经代理和直连得到同一个访客地址时，应命中相同的待审记录。
	app.trustProxy = false
	post("[2001:db8::2]:7777", "third", 429, "192.0.2.3")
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

func TestFriendApplicationRateLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		app := testApplication(t)
		app.friendIPSecret = bytes.Repeat([]byte{1}, friendIPSecretBytes)
		if err := app.adminInsertFriendLink(testPreparedFriendLink("Old", "https://old.example/", "old.example")); err != nil {
			t.Fatal(err)
		}
		mux := app.routes()
		post := func(r *http.Request, status int, retryAfter string) {
			t.Helper()
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, r)
			headers := w.Result().Header
			if w.Code != status || headers.Get("Retry-After") != retryAfter || headers.Get("Cache-Control") != "no-store" {
				t.Fatalf("got %d %s headers=%v, want %d retry=%q", w.Code, w.Body, headers, status, retryAfter)
			}
			if retryAfter != "" && w.Body.String() != `{"error":"rate_limited"}` {
				t.Fatalf("unexpected rate limit response: %s", w.Body)
			}
		}

		// 一次无效 JSON 和九次重复申请都要计入同一来源，且不占待审名额。
		bad := httptest.NewRequest(http.MethodPost, "/api/friend-applications", strings.NewReader("{"))
		bad.Header.Set("Content-Type", "application/json")
		bad.RemoteAddr = "192.0.2.1:10"
		post(bad, 400, "")
		const gap = 1500 * time.Millisecond
		time.Sleep(gap)
		for range 9 {
			post(friendApplicationRequest("192.0.2.1:11", "old"), 202, "")
		}
		const peer = "[::ffff:192.0.2.1]:12"
		post(friendApplicationRequest(peer, "paper"), 429, "59")
		if links, err := app.getAllFriendLinks("pending"); err != nil || len(links) != 0 {
			t.Fatalf("rate limited request left %d pending links, err=%v", len(links), err)
		}
		post(friendApplicationRequest("192.0.2.2:10", "other"), 202, "")

		// 恰好满一分钟时只释放第一个名额，再过 1.5 秒释放其余九个。
		time.Sleep(time.Minute - gap - time.Millisecond)
		post(friendApplicationRequest(peer, "paper"), 429, "1")
		time.Sleep(time.Millisecond)
		post(friendApplicationRequest(peer, "paper"), 202, "")
		post(friendApplicationRequest(peer, "paper"), 429, "2")
		time.Sleep(gap)
		post(friendApplicationRequest(peer, "paper"), 429, "")
	})
}

func TestFriendRateSourceCapacity(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		app := testApplication(t)
		app.friendIPSecret = bytes.Repeat([]byte{1}, friendIPSecretBytes)
		mux := app.routes()
		post := func(peer, site string, status int, body, retry string) {
			t.Helper()
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, friendApplicationRequest(peer, site))
			if w.Code != status || w.Body.String() != body || w.Header().Get("Retry-After") != retry {
				t.Fatalf("peer=%s: got %d %s retry=%q, want %d %s retry=%q", peer, w.Code, w.Body,
					w.Header().Get("Retry-After"), status, body, retry)
			}
		}
		const busy = `{"error":"applications_unavailable"}`
		const received = `{"result":"received"}`
		const limited = `{"error":"rate_limited"}`

		// 第一个来源在第 60 秒过期，第二个在第 65 秒过期。
		app.allowFriendApplication([]byte("first"))
		time.Sleep(5 * time.Second)
		app.allowFriendApplication([]byte("second"))
		time.Sleep(5 * time.Second)
		for i := range maxFriendRequestSources - 3 {
			app.allowFriendApplication([]byte(fmt.Sprint(i)))
		}
		const active = "192.0.2.1:1234"
		key, err := app.friendIPKey(friendApplicationRequest(active, "a"))
		if err != nil {
			t.Fatal(err)
		}
		for range 9 {
			app.allowFriendApplication(key)
		}
		post("192.0.2.2:1234", "b", 503, busy, "")
		if links, err := app.getAllFriendLinks("pending"); err != nil || len(links) != 0 {
			t.Fatalf("full limiter left %d applications, err=%v", len(links), err)
		}
		// 满表不会挤掉已有来源的计数，也不阻止它使用最后一次额度。
		post(active, "a", 202, received, "")
		post(active, "a", 429, limited, "60")

		time.Sleep(50 * time.Second)
		post("192.0.2.2:1234", "b", 202, received, "")
		post(active, "a", 429, limited, "10")
		time.Sleep(5*time.Second - time.Millisecond)
		post("192.0.2.3:1234", "c", 503, busy, "")
		time.Sleep(time.Millisecond)
		post("192.0.2.3:1234", "c", 202, received, "")
		if len(app.friendRequests) != maxFriendRequestSources {
			t.Fatalf("tracked %d sources after refilling", len(app.friendRequests))
		}

		time.Sleep(time.Minute)
		app.allowFriendApplication([]byte("fresh"))
		if len(app.friendRequests) != 1 {
			t.Fatalf("expected all idle sources to be removed, got %d entries", len(app.friendRequests))
		}
	})
}

func TestFriendRateIdleCleanup(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var app application
		app.allowFriendApplication([]byte("idle"))
		app.allowFriendApplication([]byte("active"))
		time.Sleep(30 * time.Second)
		app.allowFriendApplication([]byte("active"))
		time.Sleep(30 * time.Second)
		app.allowFriendApplication([]byte("new"))
		if len(app.friendRequests) != 2 || len(app.friendRequests["active"]) == 0 || len(app.friendRequests["new"]) == 0 {
			t.Fatal("expected only the idle source to expire")
		}
	})
}

func TestConcurrentFriendRateLimit(t *testing.T) {
	t.Run("one source", func(t *testing.T) {
		var app application
		allowed := concurrentRateRequests(&app, func(int) string { return "same source" })
		if allowed != 10 {
			t.Fatalf("allowed %d concurrent requests, want 10", allowed)
		}
	})
	t.Run("last source slot", func(t *testing.T) {
		var app application
		for i := range maxFriendRequestSources - 1 {
			app.allowFriendApplication([]byte(fmt.Sprint(i)))
		}
		allowed := concurrentRateRequests(&app, func(i int) string { return fmt.Sprintf("new-%d", i) })
		if allowed != 1 || len(app.friendRequests) != maxFriendRequestSources {
			t.Fatalf("allowed %d new sources, tracking %d", allowed, len(app.friendRequests))
		}
	})
}

func concurrentRateRequests(app *application, source func(int) string) int {
	start := make(chan struct{})
	results := make(chan bool, 40)
	for i := range cap(results) {
		go func() {
			<-start
			allowed, _ := app.allowFriendApplication([]byte(source(i)))
			results <- allowed
		}()
	}
	close(start)
	allowed := 0
	for range cap(results) {
		if <-results {
			allowed++
		}
	}
	return allowed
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
