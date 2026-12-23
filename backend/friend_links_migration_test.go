package main

import (
	"os"
	"testing"
)

func TestFriendLinksMigrationPreservesRepository(t *testing.T) {
	app := testApplication(t)
	// 只在临时库模拟已完成 006 的状态，保留一条站长勾选过的仓库记录。
	_, err := app.db.Exec(`
		DROP TABLE friend_links;
		INSERT INTO repository (id, login, name, html_url, created_at, selected)
		VALUES (1, 'owner', 'blog', 'https://example.org/blog', 123, 1);
	`)
	if err != nil {
		t.Fatal(err)
	}
	script, err := os.ReadFile("migrations/007_add_friend_links.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.db.Exec(string(script)); err != nil {
		t.Fatal(err)
	}
	repos, err := app.readGitHubRepositories("owner")
	if err != nil || len(repos) != 1 || repos[0].ID != 1 || repos[0].Name != "blog" {
		t.Fatalf("selected repositories after migration: %+v, err=%v", repos, err)
	}
	checkFriendLinkConstraints(t, app)
}

func TestFriendLinksFreshSchema(t *testing.T) {
	checkFriendLinkConstraints(t, testApplication(t))
}

func checkFriendLinkConstraints(t *testing.T, app *application) {
	t.Helper()
	// 站长可以直接发布，不需要回链、IP 标识或邮件配置。
	_, err := app.db.Exec(`
		INSERT INTO friend_links (site_key, name, url, source, status, created_at, updated_at)
		VALUES ('a.example', 'A', 'https://a.example/', 'admin', 'approved', 1, 1)
	`)
	if err != nil {
		t.Fatal(err)
	}
	// 用相同的 32 字节占位值模拟来自同一 IP 的申请。
	apply := func(site string) error {
		_, err := app.db.Exec(`
			INSERT INTO friend_links (site_key, name, url, friend_url, source, pending_ip_key, created_at, updated_at)
			VALUES (?, ?, ?, ?, 'visitor', zeroblob(32), 2, 2)
		`, site, site, "https://"+site+"/", "https://"+site+"/friends")
		return err
	}
	if err := apply("a.example"); err == nil {
		t.Fatal("accepted a pending application for an approved site")
	}
	if err := apply("b.example"); err != nil {
		t.Fatal(err)
	}
	if err := apply("c.example"); err == nil {
		t.Fatal("accepted a second pending application from the same IP")
	}
	// 下架释放站点，拒绝释放待审 IP。两者都释放后，原申请才能写入。
	if _, err := app.db.Exec(`
		UPDATE friend_links SET status = 'disabled' WHERE site_key = 'a.example';
		UPDATE friend_links SET status = 'rejected', pending_ip_key = NULL WHERE site_key = 'b.example';
	`); err != nil {
		t.Fatal(err)
	}
	if err := apply("a.example"); err != nil {
		t.Fatal(err)
	}
}
