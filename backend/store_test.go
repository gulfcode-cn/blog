package main

import (
	"database/sql"
	"errors"
	"reflect"
	"testing"
	"testing/synctest"
	"time"
)

func TestUpdateCourseItemStatus(t *testing.T) {
	app := testApplication(t)
	before, err := app.readCourseItems(1)
	if err != nil {
		t.Fatal(err)
	}
	for _, status := range []string{"in_progress", "completed", "not_started", "completed"} {
		// 同一状态连续设置两次，均应成功。
		for range 2 {
			if err := app.updateCourseItemStatus(1, status); err != nil {
				t.Fatalf("set %s: %v", status, err)
			}
		}
		items, err := app.readCourseItems(1)
		want := append([]CourseItem(nil), before...)
		want[0].Status = status
		if err != nil || !reflect.DeepEqual(items, want) {
			t.Fatalf("unexpected update: %+v; err=%v", items, err)
		}
	}

	// 关闭并重新打开同一个临时数据库，确认状态确实写入文件。
	var sequence int
	var name, path string
	if err := app.db.QueryRow("PRAGMA database_list").Scan(&sequence, &name, &path); err != nil {
		t.Fatal(err)
	}
	if err := app.db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var status string
	if err := db.QueryRow("SELECT status FROM learning_items WHERE id = 1").Scan(&status); err != nil || status != "completed" {
		t.Fatalf("saved status=%q; err=%v", status, err)
	}
}

func TestUpdateCourseItemStatusErrors(t *testing.T) {
	app := testApplication(t)
	before, err := app.readCourseItems(1)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id     int
		status string
	}{
		{0, "completed"},
		{-1, "completed"},
		{1, ""},
		{1, "done"},
	} {
		if err := app.updateCourseItemStatus(tc.id, tc.status); err == nil {
			t.Fatalf("invalid input accepted: %+v", tc)
		}
	}
	if err := app.updateCourseItemStatus(999, "completed"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing item: got %v, want sql.ErrNoRows", err)
	}
	after, err := app.readCourseItems(1)
	if err != nil || !reflect.DeepEqual(after, before) {
		t.Fatalf("failed updates changed data: %+v; err=%v", after, err)
	}
	if err := app.db.Close(); err != nil {
		t.Fatal(err)
	}
	if err := app.updateCourseItemStatus(1, "completed"); err == nil {
		t.Fatal("database failure reported as success")
	}
}

func TestReadPublicFriendLinks(t *testing.T) {
	app := testApplication(t)
	links, err := app.readPublicFriendLinks()
	if err != nil || links == nil || len(links) != 0 {
		t.Fatalf("empty table: links=%#v, err=%v", links, err)
	}

	_, err = app.db.Exec(`
		INSERT INTO friend_links
			(id, site_key, name, url, icon_url, source, status, friend_url, pending_ip_key, created_at, updated_at)
		VALUES
			(1, 'a.example', 'A', 'https://a.example/', NULL, 'admin', 'approved', NULL, NULL, 1, 9),
			(2, 'b.example', 'B', 'https://b.example/', NULL, 'visitor', 'pending', 'https://b.example/links', zeroblob(32), 2, 2),
			(3, 'c.example', 'C', 'https://c.example/', NULL, 'visitor', 'rejected', 'https://c.example/links', NULL, 3, 3),
			(4, 'd.example', 'D', 'https://d.example/', NULL, 'admin', 'disabled', NULL, NULL, 4, 4),
			(5, 'e.example', '纸船', 'https://e.example/', 'https://e.example/i.png', 'visitor', 'approved', 'https://e.example/links', NULL, 5, 5)
	`)
	if err != nil {
		t.Fatal(err)
	}
	icon := "https://e.example/i.png"
	want := []publicFriendLink{
		{Name: "纸船", URL: "https://e.example/", IconURL: &icon},
		{Name: "A", URL: "https://a.example/"},
	}
	links, err = app.readPublicFriendLinks()
	if err != nil || !reflect.DeepEqual(links, want) {
		t.Fatalf("published links in descending ID order: got %+v, want %+v, err=%v", links, want, err)
	}

	if _, err := app.db.Exec("UPDATE friend_links SET status = 'disabled' WHERE id = 5"); err != nil {
		t.Fatal(err)
	}
	// 关闭空闲连接，下一次查询从同一临时数据库重新读取。
	app.db.SetMaxIdleConns(0)
	links, err = app.readPublicFriendLinks()
	if err != nil || !reflect.DeepEqual(links, want[1:]) {
		t.Fatalf("after disabling and reconnecting: links=%+v, err=%v", links, err)
	}
	if _, err := app.db.Exec("DROP TABLE friend_links"); err != nil {
		t.Fatal(err)
	}
	if links, err := app.readPublicFriendLinks(); err == nil || links != nil {
		t.Fatalf("missing table: links=%+v, err=%v", links, err)
	}
}

func TestReadPublicFriendLinksRejectsPartialResults(t *testing.T) {
	app := testApplication(t)
	// 倒序读取时第一行正常，第二行用整数溢出模拟遍历中断。
	_, err := app.db.Exec(`
		INSERT INTO friend_links (site_key, name, url, source, status, created_at, updated_at)
		VALUES ('a.example', 'A', 'https://a.example/', 'admin', 'approved', 1, 1),
		       ('b.example', 'B', 'https://b.example/', 'admin', 'approved', 2, 2);
		CREATE TEMP VIEW friend_links AS
		SELECT id, url, CASE WHEN id = 1 THEN abs(-9223372036854775808) ELSE name END AS name, icon_url, status
		FROM main.friend_links;
	`)
	if err != nil {
		t.Fatal(err)
	}
	if links, err := app.readPublicFriendLinks(); err == nil || links != nil {
		t.Fatalf("interrupted read: links=%+v, err=%v", links, err)
	}
}

func testPreparedFriendLink(name, home, siteKey string) preparedFriendLink {
	return preparedFriendLink{
		friendLinkImport: friendLinkImport{
			publicFriendLink: publicFriendLink{Name: name, URL: home},
		},
		SiteKey: siteKey,
	}
}

func TestAdminInsertFriendLink(t *testing.T) {
	app := testApplication(t)
	const siteKey = "paper.example/blog"
	fl := testPreparedFriendLink("纸船", "https://Paper.example:443/blog/", siteKey)
	before := time.Now().Unix()
	if err := app.adminInsertFriendLink(fl); err != nil {
		t.Fatal(err)
	}
	after := time.Now().Unix()
	// 同一站点换一种地址写法，重复录入不能覆盖已发布的资料。
	duplicate := testPreparedFriendLink("改名", "https://paper.example/blog", siteKey)
	if err := app.adminInsertFriendLink(duplicate); !errors.Is(err, errFriendSiteExists) {
		t.Fatalf("expected a site conflict, got %v", err)
	}

	app.db.SetMaxIdleConns(0)
	var count int
	err := app.db.QueryRow(`
		SELECT count(*) FROM friend_links
		WHERE site_key = ? AND source = 'admin' AND status = 'approved' AND version = 1
		  AND friend_url IS NULL AND icon_url IS NULL AND pending_ip_key IS NULL
		  AND notify_after IS NULL AND notify_failures = 0 AND notified_at IS NULL
		  AND created_at = updated_at AND created_at BETWEEN ? AND ?
	`, siteKey, before, after).Scan(&count)
	if err != nil || count != 1 {
		t.Fatalf("expected one published row with default notification fields, got %d, err=%v", count, err)
	}
	links, err := app.readPublicFriendLinks()
	if err != nil || !reflect.DeepEqual(links, []publicFriendLink{fl.publicFriendLink}) {
		t.Fatalf("public links after reconnect: %+v, err=%v", links, err)
	}
}

func TestAdminInsertFriendLinkPendingExpiry(t *testing.T) {
	// 用测试时钟推进一秒，确保两次录入恰好落在七天期限的两侧。
	synctest.Test(t, func(t *testing.T) {
		app := testApplication(t)
		created := time.Now().Add(-7*24*time.Hour + time.Second).Unix()
		_, err := app.db.Exec(`
			INSERT INTO friend_links (site_key, name, url, friend_url, source, status, pending_ip_key, created_at, updated_at)
			VALUES ('a.example', '原申请', 'https://a.example/', 'https://a.example/links', 'visitor', 'pending', zeroblob(32), ?, ?)
		`, created, created)
		if err != nil {
			t.Fatal(err)
		}
		fl := testPreparedFriendLink("站长录入", "https://a.example/", "a.example")
		if err := app.adminInsertFriendLink(fl); !errors.Is(err, errFriendSiteExists) {
			t.Fatalf("one second before expiry: %v", err)
		}
		if links, err := app.getAllFriendLinks("pending"); err != nil || len(links) != 1 {
			t.Fatalf("pending list one second before expiry: %+v, err=%v", links, err)
		}
		time.Sleep(time.Second)
		for _, status := range []string{"", "pending"} {
			if links, err := app.getAllFriendLinks(status); err != nil || len(links) != 0 {
				t.Fatalf("list at expiry (status=%q): %+v, err=%v", status, links, err)
			}
		}
		// 读请求只能隐藏过期待审，实际删除留给后续写事务。
		var remaining int
		if err := app.db.QueryRow("SELECT count(*) FROM friend_links WHERE status = 'pending'").Scan(&remaining); err != nil || remaining != 1 {
			t.Fatalf("pending rows after listing: %d, err=%v", remaining, err)
		}
		if err := app.adminInsertFriendLink(fl); err != nil {
			t.Fatalf("at expiry: %v", err)
		}
		app.db.SetMaxIdleConns(0)
		var total, published int
		err = app.db.QueryRow(`
			SELECT count(*), count(*) FILTER (WHERE source = 'admin' AND status = 'approved'
				AND name = '站长录入' AND pending_ip_key IS NULL)
			FROM friend_links WHERE site_key = 'a.example'
		`).Scan(&total, &published)
		if err != nil || total != 1 || published != 1 {
			t.Fatalf("after expiry: total=%d published=%d err=%v", total, published, err)
		}
	})
}

func TestAdminInsertFriendLinkRollsBackCleanup(t *testing.T) {
	app := testApplication(t)
	_, err := app.db.Exec(`
		INSERT INTO friend_links (site_key, name, url, friend_url, source, status, pending_ip_key, created_at, updated_at)
		VALUES ('a.example', '原申请', 'https://a.example/', 'https://a.example/links', 'visitor', 'pending', zeroblob(32), 1, 1);
		CREATE TRIGGER reject_insert BEFORE INSERT ON friend_links BEGIN
			SELECT RAISE(ABORT, 'test insert failure');
		END;
	`)
	if err != nil {
		t.Fatal(err)
	}
	fl := testPreparedFriendLink("站长录入", "https://a.example/", "a.example")
	if err := app.adminInsertFriendLink(fl); err == nil || errors.Is(err, errFriendSiteExists) {
		t.Fatalf("expected an insert failure, got %v", err)
	}
	app.db.SetMaxIdleConns(0)
	var count int
	err = app.db.QueryRow(`
		SELECT count(*) FROM friend_links WHERE site_key = 'a.example' AND status = 'pending'
		  AND name = '原申请' AND pending_ip_key = zeroblob(32) AND created_at = 1
	`).Scan(&count)
	if err != nil || count != 1 {
		t.Fatalf("missing original application after rollback: count=%d err=%v", count, err)
	}
}

func TestAdminInsertFriendLinkReturnsCommitError(t *testing.T) {
	app := testApplication(t)
	// 延迟外键检查，让 INSERT 成功，直到提交时才发现引用不存在。
	_, err := app.db.Exec(`
		CREATE TABLE commit_check (friend_id INTEGER REFERENCES friend_links(id) DEFERRABLE INITIALLY DEFERRED);
		CREATE TRIGGER check_friend_commit AFTER INSERT ON friend_links BEGIN
			INSERT INTO commit_check VALUES (-1);
		END;
	`)
	if err != nil {
		t.Fatal(err)
	}
	fl := testPreparedFriendLink("A", "https://a.example/", "a.example")
	if err := app.adminInsertFriendLink(fl); err == nil {
		t.Fatal("reported success after a failed commit")
	}
}

func TestReviewFriendLinkExpiry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		app := testApplication(t)
		created := time.Now().Add(-7*24*time.Hour + time.Second).Unix()
		_, err := app.db.Exec(`
			INSERT INTO friend_links
				(id, site_key, name, url, friend_url, source, status, created_at, updated_at, pending_ip_key)
			VALUES (1, 'a.example', 'A', 'https://a.example/', 'https://a.example/f', 'visitor', 'pending', ?, ?, zeroblob(32)),
			       (2, 'b.example', 'B', 'https://b.example/', 'https://b.example/f', 'visitor', 'pending', ?, ?, randomblob(32))
		`, created, created, created, created)
		if err != nil {
			t.Fatal(err)
		}
		fl, err := app.changeFriendLinkStatus(1, 1, "approve")
		if err != nil || fl.Status != "approved" || fl.UpdatedAt.Unix() != time.Now().Unix() {
			t.Fatalf("one second before expiry: %+v, err=%v", fl, err)
		}

		time.Sleep(time.Second)
		for _, action := range []string{"approve", "reject"} {
			if _, err := app.changeFriendLinkStatus(2, 1, action); !errors.Is(err, errFriendLinkConflict) {
				t.Fatalf("%s at expiry: %v", action, err)
			}
		}
		// 其他站点的下架和手动删除都不应顺带清理这条过期申请。
		if _, err := app.changeFriendLinkStatus(1, 2, "disable"); err != nil {
			t.Fatal(err)
		}
		if _, err := app.changeDisabledFriendLink(1, 3, "delete"); err != nil {
			t.Fatal(err)
		}
		var remaining int
		err = app.db.QueryRow("SELECT count(*) FROM friend_links WHERE id=2 AND status='pending' AND version=1").Scan(&remaining)
		if err != nil || remaining != 1 {
			t.Fatalf("expired application was changed: count=%d, err=%v", remaining, err)
		}
		if _, err := app.changeFriendLinkStatus(99, 1, "approve"); !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("missing application: %v", err)
		}
	})
}

func TestRestoreFriendLink(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		app := testApplication(t)
		created := time.Now().Add(-7*24*time.Hour + time.Second).Unix()
		_, err := app.db.Exec(`
			INSERT INTO friend_links
				(id, site_key, name, url, source, status, version, friend_url, pending_ip_key, created_at, updated_at)
			VALUES
				(1, 'a.example', 'A', 'https://a.example/', 'admin', 'disabled', 2, NULL, NULL, 1, 2),
				(2, 'a.example', 'B', 'https://a.example/', 'visitor', 'pending', 1, 'https://a.example/f', zeroblob(32), ?, ?),
				(3, 'a.example', 'C', 'https://a.example/', 'admin', 'disabled', 4, NULL, NULL, 1, 2)
		`, created, created)
		if err != nil {
			t.Fatal(err)
		}
		wantError := func(id, version int64, want error) {
			t.Helper()
			if _, err := app.changeDisabledFriendLink(id, version, "restore"); !errors.Is(err, want) {
				t.Fatalf("restore %d at version %d: got %v, want %v", id, version, err, want)
			}
		}
		wantError(9, 1, sql.ErrNoRows)
		wantError(2, 1, errFriendLinkConflict)
		wantError(1, 2, errFriendSiteExists) // 待审还差一秒到期。

		time.Sleep(time.Second)
		wantError(2, 1, errFriendLinkConflict) // 待审刚到期，记录仍在。
		wantError(1, 1, errFriendLinkConflict)
		fl, err := app.changeDisabledFriendLink(1, 2, "restore")
		if err != nil || fl.ID != 1 || fl.Status != "approved" || fl.Version != 3 || fl.UpdatedAt.Unix() != time.Now().Unix() {
			t.Fatalf("restore at expiry: %+v, err=%v", fl, err)
		}
		wantError(2, 1, sql.ErrNoRows)       // 恢复成功后，过期待审才被清理。
		wantError(3, 4, errFriendSiteExists) // 同站的第一条记录已恢复发布。
		app.db.SetMaxIdleConns(0)
		links, err := app.getAllFriendLinks("")
		if err != nil || len(links) != 2 || !reflect.DeepEqual(links[1], fl) {
			t.Fatalf("after reconnect: %+v, err=%v", links, err)
		}
		if links[0].ID != 3 || links[0].Status != "disabled" || links[0].Version != 4 {
			t.Fatalf("site conflict changed the other link: %+v", links[0])
		}
	})
}

func TestConcurrentDeleteAndRestoreFriendLink(t *testing.T) {
	app := testApplication(t)
	app.db.SetMaxOpenConns(2)
	if _, err := app.db.Exec(`
		INSERT INTO friend_links (id, site_key, name, url, source, status, version, created_at, updated_at)
		VALUES (1, 'a.example', 'A', 'https://a.example/', 'admin', 'disabled', 2, 1, 2)
	`); err != nil {
		t.Fatal(err)
	}

	start := make(chan struct{})
	change := func(action string, result chan<- error) {
		<-start
		_, err := app.changeDisabledFriendLink(1, 2, action)
		result <- err
	}
	deleted, restored := make(chan error, 1), make(chan error, 1)
	go change("delete", deleted)
	go change("restore", restored)
	close(start)
	// 删除先成功则恢复找不到目标，恢复先成功则删除遇到版本冲突。
	deleteErr, restoreErr := <-deleted, <-restored
	if deleteErr == nil && errors.Is(restoreErr, sql.ErrNoRows) {
		return
	}
	if restoreErr != nil || !errors.Is(deleteErr, errFriendLinkConflict) {
		t.Fatalf("concurrent delete and restore: delete=%v, restore=%v", deleteErr, restoreErr)
	}
}

func TestRejectedFriendLinkRetention(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		app := testApplication(t)
		cutoff := time.Now().Add(-30 * 24 * time.Hour).Unix()
		_, err := app.db.Exec(`
			INSERT INTO friend_links (id, site_key, name, url, friend_url, source, status, created_at, updated_at)
			VALUES
				(1, 'a.example', 'A', 'https://a.example/', 'https://a.example/f', 'visitor', 'rejected', 1, ?),
				(2, 'b.example', 'B', 'https://b.example/', 'https://b.example/f', 'visitor', 'rejected', 1, ?)
		`, cutoff, cutoff+1)
		if err != nil {
			t.Fatal(err)
		}
		fl := testPreparedFriendLink("C", "https://c.example/", "c.example")
		if err := app.adminInsertFriendLink(fl); err != nil {
			t.Fatal(err)
		}
		links, err := app.getAllFriendLinks("rejected")
		if err != nil || len(links) != 1 || links[0].ID != 2 {
			t.Fatalf("expected only the recent rejection: %+v, err=%v", links, err)
		}
	})
}

func TestInsertFriendLinkUsesCallerTransaction(t *testing.T) {
	app := testApplication(t)
	tx, err := app.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	friendURL, iconURL := "https://a.example/links", "https://a.example/icon.png"
	link := testPreparedFriendLink("A", "https://a.example/", "a.example")
	link.FriendURL = &friendURL
	link.IconURL = &iconURL
	fl := newFriendLink{
		preparedFriendLink: link,
		Source:             "visitor",
		Status:             "pending",
		PendingIPKey:       make([]byte, 32),
	}
	if err := insertFriendLink(tx, fl); err != nil {
		t.Fatal(err)
	}
	var count int
	err = tx.QueryRow(`
		SELECT count(*) FROM friend_links
		WHERE site_key = 'a.example' AND name = 'A' AND url = 'https://a.example/'
		  AND source = 'visitor' AND status = 'pending'
		  AND friend_url = ? AND icon_url = ? AND pending_ip_key = ?
		  AND notify_after IS NULL AND notify_failures = 0 AND notified_at IS NULL
	`, friendURL, iconURL, fl.PendingIPKey).Scan(&count)
	if err != nil || count != 1 {
		t.Fatalf("pending row inside transaction: count=%d, err=%v", count, err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if err := app.db.QueryRow("SELECT count(*) FROM friend_links").Scan(&count); err != nil || count != 0 {
		t.Fatalf("after rollback: count=%d, err=%v", count, err)
	}
}
