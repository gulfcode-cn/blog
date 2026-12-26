package main

import (
	"database/sql"
	"encoding/json/v2"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"sync"
	"time"
)

// application 保存处理请求时共用的资源；方法通过 app.db 使用数据库。
type application struct {
	db               *sql.DB
	adminPassword    passwordRecord
	adminOrigin      string
	friendIPSecret   []byte
	trustProxy       bool
	repositorySyncMu sync.Mutex

	disabledFriendMu      sync.Mutex
	friendRateMu          sync.Mutex
	friendRequests        map[string][]time.Time
	friendRateLastCleanup time.Time
	friendRateNextExpiry  time.Time
}

func (app *application) routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/course-editions", app.handleCourseEditions)
	mux.HandleFunc("GET /api/course-editions/{id}/items", app.handleCourseItems)
	mux.HandleFunc("POST /api/admin/login", app.handleAdminLogin)
	mux.HandleFunc("PATCH /api/learning-items/{id}/status", app.requireAdmin(app.handleUpdateCourseItemStatus))
	mux.HandleFunc("POST /api/admin/logout", app.handleAdminLogout)
	mux.HandleFunc("GET /api/admin/session", app.handleRequestAdminStatus)
	mux.HandleFunc("GET /api/admin/github/repositories", app.requireAdmin(app.handleAdminGetRepos))
	mux.HandleFunc("POST /api/course-imports", app.requireAdmin(app.handleStoreImportCourse))
	mux.HandleFunc("GET /api/github/contributions", app.handleGitHubContributions)
	mux.HandleFunc("GET /api/github/repositories/gulfcode-cn", app.handleGitHubRepositories)
	mux.HandleFunc("POST /api/github/repositories/gulfcode-cn/sync", app.requireAdmin(app.handleSyncRepositories))
	mux.HandleFunc("PATCH /api/github/repositories/select/{id}", app.requireAdmin(app.handleSelectRepository))
	mux.HandleFunc("GET /api/friends", app.handlePublicFriendLinks)
	mux.HandleFunc("POST /api/admin/friends", app.requireAdmin(app.handleAdminInsertFriendLink))
	mux.HandleFunc("GET /api/admin/friends", app.requireAdmin(app.handleAdminGetAllFriendLinks))
	mux.HandleFunc("PATCH /api/admin/friends/{id}", app.requireAdmin(app.handleChangeFriendLinkStatus))
	mux.HandleFunc("POST /api/friend-applications", app.handlePendFriendLink)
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

// handleUpdateCourseItemStatus 解析状态修改请求并映射更新错误；实际路由由 requireAdmin 保护。
func (app *application) handleUpdateCourseItemStatus(w http.ResponseWriter, r *http.Request) {
	itemID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || itemID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_item_id"})
		return
	}
	var input struct {
		Status string `json:"status"`
	}
	err = json.UnmarshalRead(
		r.Body,
		&input,
		json.RejectUnknownMembers(true),
	)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	if err = app.updateCourseItemStatus(itemID, input.Status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "learning_item_not_found"})
			return
		} else if errors.Is(err, errInvalidStatus) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_status"})
			return
		} else {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_error"})
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": input.Status})
}

// handleAdminLogin 校验管理员密码并设置会话 Cookie。
func (app *application) handleAdminLogin(w http.ResponseWriter, r *http.Request) {
	var inputPassword struct {
		Password string `json:"password"`
	}
	if err := json.UnmarshalRead(r.Body, &inputPassword, json.RejectUnknownMembers(true)); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	if !verifyPassword(inputPassword.Password, app.adminPassword) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid_credentials"})
		return
	}
	cookieToken, err := app.createAdminSession()
	if err != nil {
		log.Printf("create admin session: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_error"})
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "admin_session",
		Value:    cookieToken,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   24 * 60 * 60,
		Secure:   false, // 本地 HTTP 开发使用；正式 HTTPS 部署时设为 true。
	})
	writeJSON(w, http.StatusOK, map[string]bool{"authenticated": true})
}

// handleAdminLogout 删除当前会话并清除 Cookie；无会话时也允许重复退出。
func (app *application) handleAdminLogout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("admin_session")
	if err == nil {
		err = app.deleteAdminSession(cookie.Value)
		if err != nil {
			log.Printf("delete admin session: %v", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_error"})
			return
		}
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "admin_session",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   false,
	})
	writeJSON(w, http.StatusOK, map[string]bool{"authenticated": false})
}

// handleRequestAdminStatus 查询当前登录状态；未登录返回 false，数据库故障返回 500。
func (app *application) handleRequestAdminStatus(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("admin_session")
	if errors.Is(err, http.ErrNoCookie) {
		writeJSON(w, http.StatusOK, map[string]bool{"authenticated": false})
		return
	}
	if authorized, err := app.validateAdminSession(cookie.Value); err != nil {
		log.Printf("validate admin session: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_error"})
		return
	} else if authorized {
		writeJSON(w, http.StatusOK, map[string]bool{"authenticated": true})
		return
	} else {
		writeJSON(w, http.StatusOK, map[string]bool{"authenticated": false})
	}
}

// handleStoreImportCourse 限制正文大小，解析、规范化并校验课程，再调用事务保存。
// 路由由 requireAdmin 保护；输入错误返回 400，超限返回 413，保存故障返回 500。
func (app *application) handleStoreImportCourse(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxCourseImportBytes)
	defer r.Body.Close()
	data, err := io.ReadAll(r.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "course_import_too_large"})
		} else {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		}
		return
	}
	course, err := decodeCourseImport(data)
	if err != nil {
		if errors.Is(err, errInvalidCourseImport) {
			writeCourseImportValidationError(w, err)
		} else {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		}
		return
	}
	normalizeCourseImport(&course)
	if err := validateCourseImport(course); err != nil {
		writeCourseImportValidationError(w, err)
		return
	}

	result, err := app.storeCourse(course)
	if err != nil {
		if errors.Is(err, errInvalidCourseImport) {
			writeCourseImportValidationError(w, err)
		} else {
			log.Printf("import course: %v", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_error"})
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"import": string(result)})
}

func (app *application) handleGitHubContributions(w http.ResponseWriter, r *http.Request) {
	var response struct {
		Calendar *contributionCalendarMetadata `json:"calendar"`
		Days     []ContributionDay             `json:"days"`
	}
	calendar, days, err := app.readContributions("gulfcode-cn")
	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, http.StatusOK, response)
		return
	}
	if err != nil {
		log.Printf("read GitHub contributions: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_error"})
		return
	}
	response.Calendar = &calendar
	response.Days = days
	writeJSON(w, http.StatusOK, response)
}

func (app *application) handleGitHubRepositories(w http.ResponseWriter, r *http.Request) {
	repositories, err := app.readGitHubRepositories("gulfcode-cn")
	if err != nil {
		log.Printf("read selected GitHub repositories: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_error"})
		return
	}
	writeJSON(w, http.StatusOK, repositories)
}

func (app *application) handleSyncRepositories(w http.ResponseWriter, r *http.Request) {
	if err := app.syncRepositories("gulfcode-cn"); err != nil {
		log.Printf("sync GitHub repositories: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_error"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"synced": true})
}

func (app *application) handleSelectRepository(w http.ResponseWriter, r *http.Request) {
	repositoryID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || repositoryID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_repository_id"})
		return
	}
	err = app.selectGitHubRepository("gulfcode-cn", repositoryID)
	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "repository_not_found"})
		return
	}
	if err != nil {
		log.Printf("change selection for GitHub repository %d: %v", repositoryID, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_error"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"selected_status_changed": true})
}

func (app *application) handleAdminGetRepos(w http.ResponseWriter, r *http.Request) {
	repos, err := app.readAllGitHubRepositories("gulfcode-cn")
	if err != nil {
		log.Printf("read admin GitHub repositories: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_error"})
		return
	}
	writeJSON(w, http.StatusOK, repos)
}

// handlePublicFriendLinks 返回已发布的友链，读取失败时只在服务端记录原因。
func (app *application) handlePublicFriendLinks(w http.ResponseWriter, r *http.Request) {
	friendLinks, err := app.readPublicFriendLinks()
	if err != nil {
		log.Printf("%s /api/friends: %v", r.Method, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_error"})
		return
	}
	writeJSON(w, http.StatusOK, friendLinks)
}

// handleAdminInsertFriendLink 直接发布站长录入的友链，路由由 requireAdmin 保护。
func (app *application) handleAdminInsertFriendLink(w http.ResponseWriter, r *http.Request) {
	if !app.hasAdminOrigin(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "forbidden_origin"})
		return
	}

	link, err := readFriendLinkInput(w, r)
	if err != nil {
		writeFriendLinkInputError(w, err)
		return
	}
	err = app.adminInsertFriendLink(link)
	if err == nil {
		writeJSON(w, http.StatusCreated, map[string]bool{"update": true})
		return
	}
	if errors.Is(err, errFriendSiteExists) {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "site_already_exists"})
		return
	}
	log.Printf("POST /api/admin/friends: %v", err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_error"})
}

// handleAdminGetAllFriendLinks 允许站长省略 status，或指定一个有效状态。
func (app *application) handleAdminGetAllFriendLinks(w http.ResponseWriter, r *http.Request) {
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_input"})
		return
	}
	status := query.Get("status")
	allowed := []string{"pending", "approved", "rejected", "disabled"}
	if query.Has("status") && (len(query["status"]) != 1 || !slices.Contains(allowed, status)) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_input", "field": "status"})
		return
	}
	allFriendLinks, err := app.getAllFriendLinks(status)
	if err != nil {
		log.Printf("%s /api/admin/friends: %v", r.Method, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_error"})
		return
	}
	writeJSON(w, http.StatusOK, allFriendLinks)
}

// handleChangeFriendLinkStatus 分发审核、下架、恢复和删除请求，统一处理版本与站点冲突。
func (app *application) handleChangeFriendLinkStatus(w http.ResponseWriter, r *http.Request) {
	if !app.hasAdminOrigin(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "forbidden_origin"})
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_friend_id"})
		return
	}
	data, err := readJSONBody(w, r, maxFriendLinkBytes)
	if err != nil {
		writeFriendLinkInputError(w, err)
		return
	}
	var input friendLinkAction
	if err := json.Unmarshal(data, &input, json.RejectUnknownMembers(true)); err != nil {
		writeFriendLinkInputError(w, err)
		return
	}
	if input.Version <= 0 {
		writeFriendLinkInputError(w, invalidFriendField("version", "must be a positive integer"))
		return
	}

	var link adminFriendLink
	switch input.Action {
	case "restore", "delete":
		link, err = app.changeDisabledFriendLink(id, input.Version, input.Action)
	case "disable", "approve", "reject":
		link, err = app.changeFriendLinkStatus(id, input.Version, input.Action)
	default:
		writeFriendLinkInputError(w, invalidFriendField("action", `must be "disable", "approve", "reject", "restore" or "delete"`))
		return
	}

	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, link)
	case errors.Is(err, sql.ErrNoRows):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "friend_link_not_found"})
	case errors.Is(err, errFriendLinkConflict):
		writeJSON(w, http.StatusConflict, map[string]string{"error": "friend_link_conflict"})
	case errors.Is(err, errFriendSiteExists):
		writeJSON(w, http.StatusConflict, map[string]string{"error": "site_already_exists"})
	default:
		log.Printf("PATCH /api/admin/friends/%d (%s): %v", id, input.Action, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_error"})
	}
}

// handlePendFriendLink 即使收到管理员 Cookie 也只按访客申请处理。
func (app *application) handlePendFriendLink(w http.ResponseWriter, r *http.Request) {
	ipKey, err := app.friendIPKey(r)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "applications_unavailable"})
		return
	}
	// 格式错误和重复提交也占用请求额度，超限时不再解析正文或访问数据库。
	allowed, retryAfter := app.allowFriendApplication(ipKey)
	if !allowed {
		if retryAfter > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
			writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "rate_limited"})
		} else {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "applications_unavailable"})
		}
		return
	}

	link, err := readFriendApplication(w, r)
	if err != nil {
		writeFriendLinkInputError(w, err)
		return
	}
	err = app.pendFriendLink(link, ipKey)
	switch {
	case err == nil:
		writeJSON(w, http.StatusAccepted, map[string]string{"result": "received"})
	case errors.Is(err, errIPPending):
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "ip_pending"})
	case errors.Is(err, errPendingQueueFull):
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "applications_unavailable"})
	default:
		log.Printf("POST /api/friend-applications: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_error"})
	}
}
