package main

import "time"

// CourseEdition 是一个具体课程版本；JSON 标签保持现有前端接口约定。
type CourseEdition struct {
	ID           int             `json:"id"`
	CourseName   string          `json:"course_name"`
	EditionLabel string          `json:"edition_label"`
	SourceURL    string          `json:"source_url"`
	Progress     *CourseProgress `json:"progress"`
}

// CourseProgress 汇总当前学习项。没有当前学习项时，课程的 Progress 为 nil。
type CourseProgress struct {
	Percentage float64 `json:"percentage"`
	Status     string  `json:"status"`
}

// CourseItem 是课程版本中的一个学习项。
// 数据库列为 course_edition_id，JSON 仍叫 edition_id，两者不必同名。
// 用于向前端返回数据库中的学习项及其当前进度。
type CourseItem struct {
	ID              int    `json:"id"`
	CourseEditionID int    `json:"edition_id"`
	Kind            string `json:"kind"`
	Title           string `json:"title"`
	SourceURL       string `json:"source_url"`
	Status          string `json:"status"`
	Position        int    `json:"position"`
	IsOutdated      bool   `json:"is_outdated"`
}

// CourseImport 接收课程清单 JSON；不包含数据库 ID 或个人学习状态。
// FormatVersion 表示文件格式版本，ReviewNotes 保留供人工核对的说明，目前不入库。
type CourseImport struct {
	FormatVersion int                 `json:"format_version"`
	CourseName    string              `json:"course_name"`
	EditionLabel  string              `json:"edition_label"`
	SourceURL     string              `json:"source_url"`
	Groups        []CourseImportGroup `json:"groups"`
	Items         []CourseImportItem  `json:"items"`
	ReviewNotes   []string            `json:"review_notes"`
}

// CourseImportGroup 描述文件中的分组；Key 在该课程内标识分组，不是数据库 ID。
type CourseImportGroup struct {
	Key   string `json:"key"`
	Title string `json:"title"`
}

// CourseImportItem 描述待导入的学习项；GroupKey 为空表示不分组，非空时引用分组 Key。
// 保存时由后端生成 ID、按数组顺序赋予 Position，并将新项状态设为 not_started。
type CourseImportItem struct {
	Key       string `json:"key"`
	Kind      string `json:"kind"`
	Title     string `json:"title"`
	SourceURL string `json:"source_url"`
	GroupKey  string `json:"group_key"`
}

type ContributionDay struct {
	Date              string `json:"date"`
	ContributionCount int    `json:"contributionCount"`
	ContributionLevel string `json:"contributionLevel"`
}

type ContributionWeek struct {
	ContributionDays []ContributionDay `json:"contributionDays"`
}

type ContributionCalendar struct {
	TotalContributions int                `json:"totalContributions"`
	ContributionWeeks  []ContributionWeek `json:"weeks"`
}

type ContributionsCollection struct {
	ContributionCalendar ContributionCalendar `json:"contributionCalendar"`
}

type User struct {
	Login                   string                  `json:"login"`
	ContributionsCollection ContributionsCollection `json:"contributionsCollection"`
}

type Data struct {
	User *User `json:"user"`
}

type jsonData struct {
	Message string `json:"message"` // HTTP 错误的 JSON 正文可能包含顶层 message。
	Data    Data   `json:"data"`
	Errors  []struct {
		Message string `json:"message"` // GraphQL 查询可以返回多条错误。
	} `json:"errors"`
}

type contributionCalendarMetadata struct {
	CoveredFrom    string    `json:"coveredFrom"`
	CoveredThrough string    `json:"coveredThrough"`
	SyncedAt       time.Time `json:"syncedAt"`
}

type repository struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	HTMLURL     string    `json:"html_url"`
	CreatedAt   time.Time `json:"created_at"`
	Description *string   `json:"description"`
	Language    *string   `json:"language"`
}

type adminRepository struct {
	repository
	Selected bool `json:"selected"`
}

type publicFriendLink struct {
	Name    string  `json:"name"`
	URL     string  `json:"url"`
	IconURL *string `json:"icon_url"`
}

type friendLinkImport struct {
	publicFriendLink
	FriendURL *string `json:"friend_url"`
}

// adminFriendLink 只包含管理页可见的字段。只有待审记录有截止时间。
type adminFriendLink struct {
	friendLinkImport
	ID        int64      `json:"id"`
	SiteKey   string     `json:"site_key"`
	Source    string     `json:"source"`
	Status    string     `json:"status"`
	Version   int64      `json:"version"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	ExpiresAt *time.Time `json:"expires_at"`
}

// friendLinkAction 携带站长选择的操作和页面上看到的版本。目标状态由服务端决定。
type friendLinkAction struct {
	Action  string `json:"action"`
	Version int64  `json:"version"`
}
