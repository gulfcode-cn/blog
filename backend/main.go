package main

import (
	"database/sql"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	_ "modernc.org/sqlite"
)

/* name rule of edition id:
* SQL: course_edition_id
* Golang: CourseEditionID
* JSON: edition_id
 */

// main 只负责启动程序；从 backend 目录执行 go run .。
func main() {
	if len(os.Args) > 1 && os.Args[1] == "init-password" {
		var inputPassword string
		fmt.Printf("please input password: ")
		//for fmt.Scan(&inputPassword); initPassword(inputPassword); fmt.Printf("please try again: "){}
		_, err := fmt.Scan(&inputPassword)
		if err != nil {
			fmt.Printf("error: input error %v", err)
			os.Exit(1)
		}
		if initPassword(inputPassword) {
			fmt.Printf("init success!\n")
		} else {
			os.Exit(1)
		}
		return
	}
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// 连接池里的每条连接都启用外键，短暂的并发写入冲突最多等待约 1 秒。
const sqlitePragmas = "_pragma=foreign_keys(1)&_pragma=busy_timeout(1000)"

func run() error {
	// sql.DB 是可共享的连接池，整个服务复用它，不必每次请求重新打开。
	db, err := sql.Open("sqlite", "file:data/blog.db?mode=rw&"+sqlitePragmas)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	var foreignKeys int
	err = db.QueryRow("PRAGMA foreign_keys").Scan(&foreignKeys)
	if err != nil {
		return fmt.Errorf("query row: %w", err)
	}
	log.Printf("foreignKeys: %d", foreignKeys)
	record, err := loadPasswordRecord("data/admin-password.json")
	if err != nil {
		return fmt.Errorf("error: read file %w", err)
	}
	adminOrigin := os.Getenv("BLOG_ADMIN_ORIGIN")
	if adminOrigin == "" {
		adminOrigin = "http://127.0.0.1:5173"
	}
	friendIPSecret, trustProxy := loadFriendIPConfig()
	app := application{
		db:             db,
		adminPassword:  record,
		adminOrigin:    adminOrigin,
		friendIPSecret: friendIPSecret,
		trustProxy:     trustProxy,
	}
	log.Println("listening on http://127.0.0.1:8080/api/course-editions")
	token := os.Getenv("BLOG_GITHUB_TOKEN")
	if token == "" {
		log.Print("GitHub calendar sync disabled: BLOG_GITHUB_TOKEN is not set")
	} else {
		go app.runCalendarSync(token, "gulfcode-cn")
	}
	return http.ListenAndServe("127.0.0.1:8080", app.routes())
}

// loadFriendIPConfig 默认使用直连地址。代理配置有误时暂停申请，避免把所有访客算作同一来源。
func loadFriendIPConfig() ([]byte, bool) {
	value, ok := os.LookupEnv("BLOG_TRUST_PROXY")
	if !ok {
		value = "false"
	}
	trustProxy, err := strconv.ParseBool(value)
	if err != nil {
		log.Print("Friend applications disabled: BLOG_TRUST_PROXY must be a boolean")
		return nil, false
	}
	return loadFriendIPSecret(), trustProxy
}

// loadFriendIPSecret 配置无效时只暂停新申请。解码失败时也要丢弃已解码的前缀。
func loadFriendIPSecret() []byte {
	secret, err := hex.DecodeString(os.Getenv("BLOG_FRIEND_IP_SECRET"))
	if err != nil || len(secret) != friendIPSecretBytes {
		log.Printf("Friend applications disabled: BLOG_FRIEND_IP_SECRET must contain %d hexadecimal characters", hex.EncodedLen(friendIPSecretBytes))
		return nil
	}
	return secret
}
