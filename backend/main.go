package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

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

func run() error {
	// sql.DB 是可共享的连接池，整个服务复用它，不必每次请求重新打开。
	db, err := sql.Open("sqlite", "file:data/blog.db?mode=rw&_pragma=foreign_keys(1)")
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
	app := application{db: db, adminPassword: record, adminOrigin: adminOrigin}
	log.Println("listening on http://127.0.0.1:8080/api/course-editions")
	token := os.Getenv("BLOG_GITHUB_TOKEN")
	if token == "" {
		log.Print("GitHub calendar sync disabled: BLOG_GITHUB_TOKEN is not set")
	} else {
		go app.runCalendarSync(token, "gulfcode-cn")
	}
	return http.ListenAndServe("127.0.0.1:8080", app.routes())
}
