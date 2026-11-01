package main

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strconv"
)

// application 保存处理请求时共用的资源；方法通过 app.db 使用数据库。
type application struct {
	db *sql.DB
}

func (app *application) routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/course-editions", app.handleCourseEditions)
	mux.HandleFunc("GET /api/course-editions/{id}/items", app.handleCourseItems)
	return mux
}

// handleCourseEditions 返回课程 JSON 数组；读取失败时返回通用 500 错误。
func (app *application) handleCourseEditions(w http.ResponseWriter, r *http.Request) {
	courses, err := app.readCourseEditions()
	if err != nil {
		log.Printf("read course editions: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_error"})
		return
	}
	writeJSON(w, http.StatusOK, courses)
}

// handleCourseItems 从当前请求路径读取课程 ID，不在注册路由时固定某个 ID。
func (app *application) handleCourseItems(w http.ResponseWriter, r *http.Request) {
	courseEditionID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || courseEditionID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_edition_id"})
		return
	}
	items, err := app.readCourseItems(courseEditionID)
	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "course_edition_not_found"})
		return
	}
	if err != nil {
		log.Printf("read course items: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_error"})
		return
	}
	writeJSON(w, http.StatusOK, items)
}
