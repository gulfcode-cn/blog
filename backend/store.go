package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"slices"
	"time"
)

var errInvalidStatus = errors.New("invalid status")

// errInvalidCourseImport 标记课程输入错误，供 handler 映射为 400。
var errInvalidCourseImport = errors.New("invalid course import")

var errFriendLinkConflict = errors.New("friend link status or version changed")

var errIPPending = errors.New("this IP already has a pending friend application")
var errPendingQueueFull = errors.New("friend application queue is full")

type CourseImportResult string

const (
	CourseImportUnchanged CourseImportResult = "unchanged"
	CourseImportUpdated   CourseImportResult = "updated"
	CourseImportCreated   CourseImportResult = "created"
	CourseImportError     CourseImportResult = "error"
)

// readCourseEditions 按 ID 读取全部课程版本及进度，无记录时返回非 nil 空切片。
func (app *application) readCourseEditions() ([]CourseEdition, error) {
	rows, err := app.db.Query(`
		SELECT edition.id, edition.course_name, edition.edition_label, edition.source_url,
		       COUNT(item.id),
		       COUNT(*) FILTER (WHERE item.status = 'in_progress'),
		       COUNT(*) FILTER (WHERE item.status = 'completed')
		FROM course_editions AS edition
		LEFT JOIN learning_items AS item
		  ON item.course_edition_id = edition.id AND item.is_outdated = 0
		GROUP BY edition.id
		ORDER BY edition.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	courses := make([]CourseEdition, 0)
	for rows.Next() {
		var course CourseEdition
		var total, inProgress, completed int
		if err := rows.Scan(&course.ID, &course.CourseName, &course.EditionLabel, &course.SourceURL, &total, &inProgress, &completed); err != nil {
			return nil, err
		}
		if total > 0 {
			status := "in_progress"
			switch {
			case completed == total:
				status = "completed"
			case completed == 0 && inProgress == 0:
				status = "not_started"
			}
			course.Progress = &CourseProgress{
				Percentage: (float64(completed) + 0.5*float64(inProgress)) / float64(total) * 100,
				Status:     status,
			}
		}
		courses = append(courses, course)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return courses, nil
}

// readCourseItems 读取指定课程的清单；课程不存在时返回 sql.ErrNoRows，
// 课程存在但没有学习项时返回空切片。数据库层不决定 HTTP 状态码。
func (app *application) readCourseItems(courseEditionID int) ([]CourseItem, error) {
	var existingID int
	if err := app.db.QueryRow("SELECT id FROM course_editions WHERE id = ?", courseEditionID).Scan(&existingID); err != nil {
		return nil, err
	}
	// ? 是参数占位符：Go 值单独传入，不能把 Go 变量名直接写进 SQL。
	rows, err := app.db.Query(`
		SELECT id, course_edition_id, kind, title, source_url, status, position, is_outdated
		FROM learning_items
		WHERE course_edition_id = ?
		ORDER BY position, id`, courseEditionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]CourseItem, 0)
	for rows.Next() {
		var item CourseItem
		if err := rows.Scan(&item.ID, &item.CourseEditionID, &item.Kind, &item.Title, &item.SourceURL, &item.Status, &item.Position, &item.IsOutdated); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

// updateCourseItemStatus 修改指定学习项的状态；学习项不存在时返回 sql.ErrNoRows。
// 重复设置为当前状态也视为成功。
func (app *application) updateCourseItemStatus(itemID int, status string) error {
	if itemID <= 0 {
		return fmt.Errorf("item id must be positive")
	}
	if !slices.Contains([]string{"in_progress", "completed", "not_started"}, status) {
		return errInvalidStatus
	}
	result, err := app.db.Exec(`
		UPDATE learning_items
		SET status = ?
		WHERE id = ?`, status, itemID)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return sql.ErrNoRows // 学习项不存在
	}
	return nil
}

// storeCourse 在一个事务中新增或更新课程清单；失败时撤销本次写入。
// 调用前由 handler 规范化并校验输入；同课程同 key 的学习项保留 ID 和状态。
func (app *application) storeCourse(course CourseImport) (CourseImportResult, error) {
	tx, err := app.db.Begin()
	if err != nil {
		return CourseImportError, fmt.Errorf("begin course import: %w", err)
	}
	// 提前返回时回滚；Commit 成功后，此调用不会撤销已提交的数据。
	defer tx.Rollback()

	var existing CourseEdition
	importResult := CourseImportCreated
	err = tx.QueryRow(`
		SELECT id, course_name, edition_label
		FROM course_editions
		WHERE source_url = ?
	`, course.SourceURL).Scan(
		&existing.ID,
		&existing.CourseName,
		&existing.EditionLabel,
	)
	if errors.Is(err, sql.ErrNoRows) {
		if err = createCourse(course, tx); err != nil {
			return CourseImportError, err
		}
	} else if err != nil {
		return CourseImportError, err
	} else {
		changed, err := checkUpdateCourseImport(course, existing, tx)
		if err != nil {
			return CourseImportError, err
		}
		if changed {
			importResult = CourseImportUpdated
		} else {
			importResult = CourseImportUnchanged
		}
	}
	if err := tx.Commit(); err != nil {
		return CourseImportError, fmt.Errorf("commit course import: %w", err)
	}
	return importResult, nil
}

func (app *application) readContributions(login string) (contributionCalendarMetadata, []ContributionDay, error) {
	var calendar contributionCalendarMetadata
	var syncedTime int64
	var days []ContributionDay
	err := app.db.QueryRow(`
		SELECT covered_from, covered_through, synced_at
		FROM contribution_calendar
		WHERE login = ?
	`, login).Scan(&calendar.CoveredFrom, &calendar.CoveredThrough, &syncedTime)
	if err != nil {
		return contributionCalendarMetadata{}, nil, fmt.Errorf("read contribution calendar metadata: %w", err)
	}
	calendar.SyncedAt = time.Unix(syncedTime, 0)
	rows, err := app.db.Query(`
		SELECT date, contribution_count, contribution_level
		FROM day
		WHERE contributor_login = ?
	`, login)
	if err != nil {
		return contributionCalendarMetadata{}, nil, fmt.Errorf("query contribution days: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var day ContributionDay
		if err = rows.Scan(&day.Date, &day.ContributionCount, &day.ContributionLevel); err != nil {
			return contributionCalendarMetadata{}, nil, fmt.Errorf("read contribution day: %w", err)
		}
		days = append(days, day)
	}
	if err := rows.Err(); err != nil {
		return contributionCalendarMetadata{}, nil, fmt.Errorf("iterate contribution days: %w", err)
	}
	return calendar, days, nil
}

func (app *application) readAllGitHubRepositories(login string) ([]adminRepository, error) {
	repos := make([]adminRepository, 0)
	rows, err := app.db.Query(`
		SELECT id, name, html_url, created_at, description, language, selected
		FROM repository
		WHERE login = ?
	`, login)
	if err != nil {
		return nil, fmt.Errorf("query GitHub repositories: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var repo adminRepository
		var createdAt int64
		if err := rows.Scan(&repo.ID, &repo.Name, &repo.HTMLURL, &createdAt, &repo.Description, &repo.Language, &repo.Selected); err != nil {
			return nil, fmt.Errorf("scan GitHub repository: %w", err)
		}
		repo.CreatedAt = time.Unix(createdAt, 0)
		repos = append(repos, repo)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate GitHub repositories: %w", err)
	}
	return repos, nil
}

// readGitHubRepositories 只返回该账号已勾选、可向访客展示的仓库。
func (app *application) readGitHubRepositories(login string) ([]repository, error) {
	repos := make([]repository, 0)
	rows, err := app.db.Query(`
		SELECT id, name, html_url, created_at, description, language
		FROM repository
		WHERE selected = ? AND login = ?
	`, 1, login)
	if err != nil {
		return nil, fmt.Errorf("query selected GitHub repositories: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var repo repository
		var createdAt int64
		if err := rows.Scan(&repo.ID, &repo.Name, &repo.HTMLURL, &createdAt, &repo.Description, &repo.Language); err != nil {
			return nil, fmt.Errorf("scan selected GitHub repository: %w", err)
		}
		repo.CreatedAt = time.Unix(createdAt, 0)
		repos = append(repos, repo)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate selected GitHub repositories: %w", err)
	}
	return repos, nil
}

func (app *application) selectGitHubRepository(login string, repositoryID int64) error {
	result, err := app.db.Exec(`
		UPDATE repository
		SET selected = 1 - selected
		WHERE login = ? AND id = ?
	`, login, repositoryID)
	if err != nil {
		return fmt.Errorf("toggle selection for repository %d: %w", repositoryID, err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count updated repositories: %w", err)
	}
	if count == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// readPublicFriendLinks 按建档编号倒序读取已发布站点的公开资料。
func (app *application) readPublicFriendLinks() ([]publicFriendLink, error) {
	rows, err := app.db.Query(`
		SELECT url, name, icon_url
		FROM friend_links
		WHERE status = ?
		ORDER BY id DESC
	`, "approved")
	if err != nil {
		return nil, fmt.Errorf("query public friend links: %w", err)
	}
	defer rows.Close()
	publicFriendLinks := make([]publicFriendLink, 0)
	for rows.Next() {
		var fl publicFriendLink
		if err := rows.Scan(&fl.URL, &fl.Name, &fl.IconURL); err != nil {
			return nil, fmt.Errorf("scan public friend link: %w", err)
		}
		publicFriendLinks = append(publicFriendLinks, fl)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate public friend links: %w", err)
	}
	return publicFriendLinks, nil
}

const friendApplicationLifetime = 7 * 24 * time.Hour
const friendRejectionLifetime = 30 * 24 * time.Hour
const maxPendingFriendLinks = 3

// newFriendLink 只用于插入，待审 IP 标识不能出现在 JSON 响应中。
type newFriendLink struct {
	preparedFriendLink
	Source       string
	Status       string
	PendingIPKey []byte `json:"-"`
}

// adminInsertFriendLink 直接发布站长录入且已通过校验的友链。
func (app *application) adminInsertFriendLink(fl preparedFriendLink) error {
	newFL := newFriendLink{
		preparedFriendLink: fl,
		Source:             "admin",
		Status:             "approved",
	}
	tx, err := app.db.Begin()
	if err != nil {
		return fmt.Errorf("begin admin friend link insert: %w", err)
	}
	defer tx.Rollback()

	if err := cleanExpiredFriendApplications(tx); err != nil {
		return err
	}

	if existing, err := checkSiteLink(tx, fl.SiteKey); err != nil {
		return err
	} else if existing {
		return errFriendSiteExists
	}

	if err := insertFriendLink(tx, newFL); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit admin friend link insert: %w", err)
	}
	return nil
}

const selectAdminFriendLink = `
	SELECT id, site_key, name, url, icon_url, friend_url, source, status, version, created_at, updated_at
	FROM friend_links`

// scanAdminFriendLink 复用同一列顺序，既能读取列表的当前行，也能读取状态变更后的单行。
func scanAdminFriendLink(row interface{ Scan(...any) error }) (adminFriendLink, error) {
	var fl adminFriendLink
	var createdAt, updatedAt int64
	if err := row.Scan(&fl.ID, &fl.SiteKey, &fl.Name, &fl.URL, &fl.IconURL, &fl.FriendURL,
		&fl.Source, &fl.Status, &fl.Version, &createdAt, &updatedAt); err != nil {
		return adminFriendLink{}, fmt.Errorf("scan admin friend link: %w", err)
	}
	fl.CreatedAt = time.Unix(createdAt, 0)
	fl.UpdatedAt = time.Unix(updatedAt, 0)
	if fl.Status == "pending" {
		expiresAt := fl.CreatedAt.Add(friendApplicationLifetime)
		fl.ExpiresAt = &expiresAt
	}
	return fl, nil
}

// getAllFriendLinks 按编号倒序读取管理列表。status 为空时保留所有状态，过期待审只隐藏、不删除。
func (app *application) getAllFriendLinks(status string) ([]adminFriendLink, error) {
	allFriendLinks := make([]adminFriendLink, 0)
	rows, err := app.db.Query(selectAdminFriendLink+`
		WHERE (? = '' OR status = ?)
		  AND (status <> 'pending' OR created_at > ?)
		ORDER BY id DESC
	`, status, status, time.Now().Add(-friendApplicationLifetime).Unix())
	if err != nil {
		return nil, fmt.Errorf("query admin friend links: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		fl, err := scanAdminFriendLink(rows)
		if err != nil {
			return nil, err
		}
		allFriendLinks = append(allFriendLinks, fl)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate admin friend links: %w", err)
	}
	return allFriendLinks, nil
}

// changeFriendLinkStatus 只允许下架和审核。恢复需要额外检查同站冲突。
func (app *application) changeFriendLinkStatus(id, version int64, action string) (adminFriendLink, error) {
	var oldStatus, newStatus string
	switch action {
	case "disable":
		oldStatus, newStatus = "approved", "disabled"
	case "approve":
		oldStatus, newStatus = "pending", "approved"
	case "reject":
		oldStatus, newStatus = "pending", "rejected"
	default:
		return adminFriendLink{}, fmt.Errorf("unsupported friend link action %q", action)
	}

	tx, err := app.db.Begin()
	if err != nil {
		return adminFriendLink{}, fmt.Errorf("begin transaction to %s friend link %d: %w", action, id, err)
	}
	defer tx.Rollback()

	fl, err := updateFriendLinkStatus(tx, id, version, oldStatus, newStatus)
	if err != nil {
		return adminFriendLink{}, err
	}
	if err := tx.Commit(); err != nil {
		return adminFriendLink{}, fmt.Errorf("commit transaction to %s friend link %d: %w", action, id, err)
	}
	return fl, nil
}

// changeDisabledFriendLink 恢复或删除指定版本的下架记录。删除成功时返回删除前的记录。
func (app *application) changeDisabledFriendLink(id, version int64, action string) (adminFriendLink, error) {
	// 恢复和删除都要先读后写，避免本进程的两个请求同时持有读锁再争写锁。
	app.disabledFriendMu.Lock()
	defer app.disabledFriendMu.Unlock()

	tx, err := app.db.Begin()
	if err != nil {
		return adminFriendLink{}, fmt.Errorf("begin transaction to %s friend link %d: %w", action, id, err)
	}
	defer tx.Rollback()

	// 先核对目标，避免恢复时的清理把状态冲突变成找不到记录。
	fl, err := scanAdminFriendLink(tx.QueryRow(selectAdminFriendLink+" WHERE id = ?", id))
	if err != nil {
		return adminFriendLink{}, fmt.Errorf("read friend link %d before %s: %w", id, action, err)
	}
	if fl.Version != version || fl.Status != "disabled" {
		return adminFriendLink{}, errFriendLinkConflict
	}

	switch action {
	case "delete":
		result, err := tx.Exec(`
			DELETE FROM friend_links
			WHERE id = ? AND version = ? AND status = 'disabled'
		`, id, version)
		if err != nil {
			return adminFriendLink{}, fmt.Errorf("delete friend link %d: %w", id, err)
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return adminFriendLink{}, fmt.Errorf("count deleted friend links: %w", err)
		}
		if affected != 1 {
			return adminFriendLink{}, errFriendLinkConflict
		}
	case "restore":
		// 只有恢复会重新占用站点名额。
		if err := cleanExpiredFriendApplications(tx); err != nil {
			return adminFriendLink{}, err
		}
		if existing, err := checkSiteLink(tx, fl.SiteKey); err != nil {
			return adminFriendLink{}, err
		} else if existing {
			return adminFriendLink{}, errFriendSiteExists
		}
		fl, err = updateFriendLinkStatus(tx, id, version, "disabled", "approved")
		if err != nil {
			return adminFriendLink{}, err
		}
	default:
		return adminFriendLink{}, fmt.Errorf("unsupported friend link action %q", action)
	}
	if err := tx.Commit(); err != nil {
		return adminFriendLink{}, fmt.Errorf("commit transaction to %s friend link %d: %w", action, id, err)
	}
	return fl, nil
}

// pendFriendLink 先通过清理取得写锁，再在同一事务内检查名额和写入。
func (app *application) pendFriendLink(preparedLink preparedFriendLink, ipKey []byte) error {
	insertFL := newFriendLink{
		preparedFriendLink: preparedLink,
		Source:             "visitor",
		Status:             "pending",
		PendingIPKey:       ipKey,
	}
	tx, err := app.db.Begin()
	if err != nil {
		return fmt.Errorf("begin friend application insert: %w", err)
	}
	defer tx.Rollback()
	if err := cleanExpiredFriendApplications(tx); err != nil {
		return err
	}

	var pendingCount int
	var ipPending bool
	if err := tx.QueryRow(`
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE pending_ip_key = ?) > 0
		FROM friend_links
		WHERE status = 'pending'
	`, ipKey).Scan(&pendingCount, &ipPending); err != nil {
		return fmt.Errorf("check pending friend application limits: %w", err)
	}
	if ipPending {
		return errIPPending
	}
	if pendingCount >= maxPendingFriendLinks {
		return errPendingQueueFull
	}

	// 已有同站记录时不覆盖资料，也不占用本次申请人的 IP 名额。
	siteExists, err := checkSiteLink(tx, preparedLink.SiteKey)
	if err != nil {
		return err
	}
	if !siteExists {
		if err := insertFriendLink(tx, insertFL); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit friend application insert: %w", err)
	}
	return nil
}

// updateFriendLinkStatus 按原状态和版本更新友链并读回结果。调用方指定允许的状态变化并管理事务。
func updateFriendLinkStatus(tx *sql.Tx, id, version int64, oldStatus, newStatus string) (adminFriendLink, error) {
	// 在 UPDATE 中判断待审期限，保留已过期但尚未清理的记录以区分 409 和 404。
	now := time.Now()
	result, err := tx.Exec(`
		UPDATE friend_links
		SET status = ?, version = version + 1, updated_at = ?,
		    pending_ip_key = NULL, notify_after = NULL
		WHERE id = ? AND version = ? AND status = ?
		  AND (status <> 'pending' OR created_at > ?)
	`, newStatus, now.Unix(), id, version, oldStatus, now.Add(-friendApplicationLifetime).Unix())
	if err != nil {
		return adminFriendLink{}, fmt.Errorf("update friend link %d from %s to %s: %w", id, oldStatus, newStatus, err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return adminFriendLink{}, fmt.Errorf("count updated friend links: %w", err)
	}

	// 同一事务内按 ID 读回。不存在时返回 sql.ErrNoRows，仍存在却没更新才是冲突。
	fl, err := scanAdminFriendLink(tx.QueryRow(selectAdminFriendLink+" WHERE id = ?", id))
	if err != nil {
		return adminFriendLink{}, err
	}
	if affected != 1 {
		return adminFriendLink{}, errFriendLinkConflict
	}

	return fl, nil
}

// insertFriendLink 只写入一条友链，事务由调用方提交或回滚。邮件提醒关闭时沿用通知字段的默认值。
func insertFriendLink(tx *sql.Tx, fl newFriendLink) error {
	now := time.Now().Unix()
	_, err := tx.Exec(`
		INSERT INTO friend_links (
			site_key, name, url, friend_url, icon_url,
			source, status, created_at, updated_at, pending_ip_key
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, fl.SiteKey, fl.Name, fl.URL, fl.FriendURL, fl.IconURL,
		fl.Source, fl.Status, now, now, fl.PendingIPKey,
	)
	if err != nil {
		return fmt.Errorf("insert friend link: %w", err)
	}
	return nil
}

// checkSiteLink 在调用方清理过期待审后，检查同站是否已有待审或已发布的记录。
func checkSiteLink(tx *sql.Tx, siteKey string) (bool, error) {
	var existing bool
	if err := tx.QueryRow(`
		SELECT EXISTS (
			SELECT 1 FROM friend_links
			WHERE site_key = ? AND status IN ('pending', 'approved')
		)
	`, siteKey).Scan(&existing); err != nil {
		return false, fmt.Errorf("check for an existing friend link: %w", err)
	}
	return existing, nil
}

// cleanExpiredFriendApplications 在同站查重前清理过期申请。待审从提交时算起，拒绝从审核时算起。
func cleanExpiredFriendApplications(tx *sql.Tx) error {
	now := time.Now()
	_, err := tx.Exec(`
		DELETE FROM friend_links
		WHERE (status = 'pending' AND created_at <= ?)
			OR (status = 'rejected' AND updated_at <= ?)
	`, now.Add(-friendApplicationLifetime).Unix(), now.Add(-friendRejectionLifetime).Unix())
	if err != nil {
		return fmt.Errorf("delete expired friend link applications: %w", err)
	}
	return nil
}

// checkUpdateCourseImport 合并已有课程的内容、分组和学习项，返回是否发生变化。
// 缺失旧项保留并标记过时，再次出现则解除标记；事务由 storeCourse 统一提交或回滚。
func checkUpdateCourseImport(course CourseImport, existing CourseEdition, tx *sql.Tx) (changed bool, err error) {

	// sync course_editions
	changed = course.CourseName != existing.CourseName ||
		course.EditionLabel != existing.EditionLabel
	if changed {
		_, err := tx.Exec(`
			UPDATE course_editions
			SET course_name = ?, edition_label = ?
			WHERE id = ?
			`,
			course.CourseName, course.EditionLabel,
			existing.ID,
		)
		if err != nil {
			return false, fmt.Errorf("update course metadata: %w", err)
		}
	}

	// sync groups
	groups := make(map[string]CourseImportGroup, len(course.Groups))
	for _, group := range course.Groups {
		groups[group.Key] = group
	}
	group_rows, err := tx.Query(`
		SELECT group_key, title, id
		FROM course_groups
		WHERE course_edition_id = ?
	`, existing.ID)
	if err != nil {
		return false, err
	}
	defer group_rows.Close()
	groupKeyToID_map := make(map[string]int64)
	var old_groups []CourseImportGroup
	for group_rows.Next() {
		var old_group CourseImportGroup
		var group_id int64
		if err := group_rows.Scan(&old_group.Key, &old_group.Title, &group_id); err != nil {
			return false, fmt.Errorf("scan course group for course %d: %w", existing.ID, err)
		}
		old_groups = append(old_groups, old_group)
		groupKeyToID_map[old_group.Key] = group_id
	}
	if err = group_rows.Err(); err != nil {
		return false, fmt.Errorf("read course groups: %w", err)
	}
	if err = group_rows.Close(); err != nil {
		return false, fmt.Errorf("close course group rows: %w", err)
	}
	for _, old_group := range old_groups {
		group_id := groupKeyToID_map[old_group.Key]
		if importGroup, ok := groups[old_group.Key]; ok {
			if importGroup.Title != old_group.Title {
				changed = true
				_, err = tx.Exec(`
					UPDATE course_groups
					SET title = ?
					WHERE id = ?
				`, importGroup.Title, group_id)
				if err != nil {
					return false, err
				}
			}
			delete(groups, old_group.Key)
		} else {
			log.Printf("course %d: group %q is absent from import; existing record retained", existing.ID, old_group.Key)
		}
	}
	for groupKey, group := range groups {
		changed = true
		result, err := tx.Exec(`
			INSERT INTO course_groups (course_edition_id, group_key, title)
			VALUES (?, ?, ?)
		`, existing.ID, groupKey, group.Title)
		if err != nil {
			return false, fmt.Errorf("insert course group %q: %w", groupKey, err)
		}
		id, err := result.LastInsertId()
		if err != nil {
			return false, fmt.Errorf("get inserted course group ID: %w", err)
		}
		groupKeyToID_map[group.Key] = id
	}

	// sync learning_items
	items := make(map[string]int, len(course.Items))
	for position, item := range course.Items {
		items[item.Key] = position
	}

	rows, err := tx.Query(`
		SELECT kind, title, position, item_key, source_url, group_id, is_outdated
		FROM learning_items
		WHERE course_edition_id = ?
		ORDER BY id
	`, existing.ID)
	if err != nil {
		return false, fmt.Errorf("query learning items for course %d: %w", existing.ID, err)
	}
	defer rows.Close()
	// 保留数据库中的实际位置；按 ID 读取的切片下标不代表展示顺序。
	type itemWithPosition struct {
		learning_item CourseImportItem
		position      int
		isOutdated    bool
	}
	var itemWithPositions []itemWithPosition
	for rows.Next() {
		var old_learning_item CourseImportItem
		var itemKey sql.NullString
		var position int
		var isOutdated bool
		var group_id sql.NullInt64

		if err = rows.Scan(&old_learning_item.Kind, &old_learning_item.Title, &position, &itemKey, &old_learning_item.SourceURL, &group_id, &isOutdated); err != nil {
			return false, err
		}
		if itemKey.Valid {
			old_learning_item.Key = itemKey.String
		} else {
			return false, fmt.Errorf("course %d contains a learning item without a stable key; migrate legacy records before reimporting", existing.ID)
		}
		old_learning_item.GroupKey = ""
		if group_id.Valid {
			err = tx.QueryRow(`
				SELECT group_key
				FROM course_groups
				WHERE id = ?
			`, group_id).Scan(&old_learning_item.GroupKey)
			if errors.Is(err, sql.ErrNoRows) {
				return false, fmt.Errorf("group %d referenced by learning item %q not found: %w", group_id.Int64, old_learning_item.Key, err)
			} else if err != nil {
				return false, fmt.Errorf("query group key for learning item %q: %w", old_learning_item.Key, err)
			}
		}
		itemWithPositions = append(itemWithPositions, itemWithPosition{learning_item: old_learning_item, position: position, isOutdated: isOutdated})
	}
	if err = rows.Err(); err != nil {
		return false, fmt.Errorf("read learning items: %w", err)
	}
	if err = rows.Close(); err != nil {
		return false, fmt.Errorf("close learning item rows: %w", err)
	}

	for _, itemWithPosition := range itemWithPositions {
		if position, ok := items[itemWithPosition.learning_item.Key]; ok {
			importItem := course.Items[position]
			old_position := itemWithPosition.position
			learning_item := itemWithPosition.learning_item
			if itemWithPosition.isOutdated || position != old_position ||
				importItem.Kind != learning_item.Kind ||
				importItem.SourceURL != learning_item.SourceURL ||
				importItem.Title != learning_item.Title ||
				importItem.GroupKey != learning_item.GroupKey {
				groupID, err := KeyToID(importItem.GroupKey, groupKeyToID_map)
				if err != nil {
					return false, err
				}
				changed = true
				_, err = tx.Exec(`
					UPDATE learning_items
					SET kind = ?, title = ?, position = ?, source_url = ?, group_id = ?, is_outdated = 0
					WHERE item_key = ? AND course_edition_id = ?
				`, importItem.Kind, importItem.Title, position, importItem.SourceURL, groupID,
					importItem.Key, existing.ID,
				)
				if err != nil {
					return false, fmt.Errorf("update learning item %q: %w", importItem.Key, err)
				}
			}
			delete(items, importItem.Key)
		} else if !itemWithPosition.isOutdated {
			// 只在标记发生变化时写入；同一文件再次导入仍可返回 unchanged。
			_, err = tx.Exec(`
				UPDATE learning_items SET is_outdated = 1
				WHERE course_edition_id = ? AND item_key = ?
			`, existing.ID, itemWithPosition.learning_item.Key)
			if err != nil {
				return false, fmt.Errorf("mark learning item %q as outdated: %w", itemWithPosition.learning_item.Key, err)
			}
			changed = true
		}
	}

	for position, item := range course.Items {
		if _, isNew := items[item.Key]; !isNew {
			continue
		}
		changed = true
		groupID, err := KeyToID(course.Items[position].GroupKey, groupKeyToID_map)
		if err != nil {
			return false, err
		}
		err = insertCourseItem(tx, int64(existing.ID), item, position, groupID)
		if err != nil {
			return false, fmt.Errorf("insert learning item %q: %w", item.Key, err)
		}
	}
	return changed, nil
}

// createCourse 新增课程、分组和学习项；新项状态为未开始，不在此处提交事务。
func createCourse(course CourseImport, tx *sql.Tx) error {
	result, err := tx.Exec(`
		INSERT INTO course_editions (course_name, edition_label, source_url)
		VALUES (?, ?, ?);
	`, course.CourseName, course.EditionLabel, course.SourceURL)
	if err != nil {
		return fmt.Errorf("insert course edition: %w", err)
	}
	courseEditionID, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("get inserted course edition ID: %w", err)
	}
	// 将文件中的分组 key 映射为数据库生成的分组 ID。
	groupIDs := make(map[string]int64)
	for _, group := range course.Groups {
		result, err := tx.Exec(`
			INSERT INTO course_groups (course_edition_id, group_key, title)
			VALUES (?, ?, ?);
		`, courseEditionID, group.Key, group.Title)
		if err != nil {
			return fmt.Errorf("insert course group: %w", err)
		}
		id, err := result.LastInsertId()
		if err != nil {
			return fmt.Errorf("get inserted course group ID: %w", err)
		}
		groupIDs[group.Key] = id
	}
	for position, item := range course.Items {
		// 无分组时保持 nil，作为 SQL NULL 写入；数组下标作为展示顺序。
		groupID, err := KeyToID(item.GroupKey, groupIDs)
		if err != nil {
			return invalidCourseField(fmt.Sprintf("items[%d].group_key", position), "must refer to a key in groups")
		}

		if err = insertCourseItem(tx, courseEditionID, item, position, groupID); err != nil {
			return fmt.Errorf("insert learning item at position %d: %w", position, err)
		}
	}
	return nil
}

func KeyToID(groupKey string, groupIDs map[string]int64) (any, error) {
	var groupID any
	if groupKey != "" {
		var ok bool
		groupID, ok = groupIDs[groupKey]
		if !ok {
			return groupID, fmt.Errorf("group %q not found in current course", groupKey)
		}
	}
	return groupID, nil
}

func insertCourseItem(tx *sql.Tx, CourseEditionID int64, item CourseImportItem, position int, groupID any) error {
	if _, err := tx.Exec(`
		INSERT INTO learning_items (course_edition_id, kind, title, status, position, item_key, source_url, group_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, CourseEditionID, item.Kind, item.Title, "not_started", position, item.Key, item.SourceURL, groupID); err != nil {
		return err
	}
	return nil
}
