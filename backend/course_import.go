package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

const maxCourseImportBytes = 1 << 20 // v1 文件上限：1 MiB，包含首尾空白。

var courseImportKeyPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// courseImportValidationError 提供字段路径和可公开的规则说明，不包含 SQL 或凭证。
// Field 中的数组下标从 0 开始，例如 items[2].key 表示第三个学习项的 key。
type courseImportValidationError struct {
	Field   string
	Message string
}

func (err *courseImportValidationError) Error() string {
	return fmt.Sprintf("%s: %s", err.Field, err.Message)
}

func (err *courseImportValidationError) validationDetails() (field, message string) {
	return err.Field, err.Message
}

func (err *courseImportValidationError) Unwrap() error {
	return errInvalidCourseImport
}

func invalidCourseField(field, message string) error {
	return &courseImportValidationError{Field: field, Message: message}
}

// decodeCourseImport 检查 JSON 类型、未知/重复字段及必填字段，保留缺失与空值的区别。
// 字段值是否符合课程规则，由规范化后的 validateCourseImport 单独判断。
func decodeCourseImport(data []byte) (CourseImport, error) {
	var course CourseImport
	if err := json.Unmarshal(data, &course, json.RejectUnknownMembers(true)); err != nil {
		return CourseImport{}, err
	}
	fields, err := requireCourseFields(data, "$", []string{
		"format_version", "course_name", "edition_label", "source_url", "groups", "items", "review_notes",
	})
	if err != nil {
		return CourseImport{}, err
	}
	for _, section := range []struct {
		name   string
		fields []string
	}{
		{"groups", []string{"key", "title"}},
		{"items", []string{"key", "kind", "title", "source_url", "group_key"}},
	} {
		var entries []jsontext.Value
		if err := json.Unmarshal(fields[section.name], &entries); err != nil {
			return CourseImport{}, err
		}
		for i, entry := range entries {
			if _, err := requireCourseFields(entry, fmt.Sprintf("%s[%d]", section.name, i), section.fields); err != nil {
				return CourseImport{}, err
			}
		}
	}
	var notes []jsontext.Value
	if err := json.Unmarshal(fields["review_notes"], &notes); err != nil {
		return CourseImport{}, err
	}
	for i, note := range notes {
		if note.Kind() == 'n' {
			return CourseImport{}, invalidCourseField(fmt.Sprintf("review_notes[%d]", i), "must not be null")
		}
	}
	return course, nil
}

// requireCourseFields 只检查对象形状；JSON 类型和额外字段已由结构体解析检查。
// 使用原始 JSON 是因为普通 string 无法区分缺失、null 和显式的空字符串。
func requireCourseFields(data jsontext.Value, path string, required []string) (map[string]jsontext.Value, error) {
	if data.Kind() != '{' {
		return nil, invalidCourseField(path, "must be an object")
	}
	var fields map[string]jsontext.Value
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	for _, name := range required {
		field := name
		if path != "$" {
			field = path + "." + name
		}
		value, ok := fields[name]
		if !ok {
			return nil, invalidCourseField(field, "is required")
		}
		if value.Kind() == 'n' {
			return nil, invalidCourseField(field, "must not be null")
		}
	}
	return fields, nil
}

// normalizeCourseImport 原地去掉文本首尾空白；不改写 URL、key 大小写或数组顺序。
// handler 持有本次请求的独立数据，规范化后的值会继续用于校验和保存。
func normalizeCourseImport(course *CourseImport) {
	course.CourseName = strings.TrimSpace(course.CourseName)
	course.EditionLabel = strings.TrimSpace(course.EditionLabel)
	course.SourceURL = strings.TrimSpace(course.SourceURL)
	for i := range course.Groups {
		group := &course.Groups[i]
		group.Key = strings.TrimSpace(group.Key)
		group.Title = strings.TrimSpace(group.Title)
	}
	for i := range course.Items {
		item := &course.Items[i]
		item.Key = strings.TrimSpace(item.Key)
		item.Kind = strings.TrimSpace(item.Kind)
		item.Title = strings.TrimSpace(item.Title)
		item.SourceURL = strings.TrimSpace(item.SourceURL)
		item.GroupKey = strings.TrimSpace(item.GroupKey)
	}
	for i := range course.ReviewNotes {
		course.ReviewNotes[i] = strings.TrimSpace(course.ReviewNotes[i])
	}
}

// validateCourseImport 检查已规范化的课程内容，不访问数据库或课程网站。
// JSON 必填/非 null 规则由 decodeCourseImport 检查；来源真实性仍由管理员核对。
func validateCourseImport(course CourseImport) error {
	if course.FormatVersion != 1 {
		return invalidCourseField("format_version", "must be 1")
	}
	for _, field := range []struct{ name, value string }{
		{"course_name", course.CourseName}, {"edition_label", course.EditionLabel},
	} {
		if strings.TrimSpace(field.value) == "" {
			return invalidCourseField(field.name, "must not be blank")
		}
	}
	if err := validateCourseURL(course.SourceURL, "source_url", false); err != nil {
		return err
	}
	if len(course.Items) < 1 || len(course.Items) > 1000 {
		return invalidCourseField("items", "must contain between 1 and 1000 items")
	}
	for i, note := range course.ReviewNotes {
		if strings.TrimSpace(note) == "" {
			return invalidCourseField(fmt.Sprintf("review_notes[%d]", i), "must not be blank")
		}
	}
	// 两种 key 分别检查唯一性；组和学习项可以同名，不同课程也可以同名。
	groups := make(map[string]bool)
	for i, group := range course.Groups {
		path := fmt.Sprintf("groups[%d]", i)
		if !courseImportKeyPattern.MatchString(group.Key) {
			return invalidCourseField(path+".key", "must use lowercase letters or digits separated by single hyphens")
		}
		if _, exists := groups[group.Key]; exists {
			return invalidCourseField(path+".key", "must be unique within groups")
		}
		if strings.TrimSpace(group.Title) == "" {
			return invalidCourseField(path+".title", "must not be blank")
		}
		groups[group.Key] = false // false 表示还没有学习项引用这个组。
	}
	itemKeys := make(map[string]bool)
	for i, item := range course.Items {
		path := fmt.Sprintf("items[%d]", i)
		if !courseImportKeyPattern.MatchString(item.Key) {
			return invalidCourseField(path+".key", "must use lowercase letters or digits separated by single hyphens")
		}
		if itemKeys[item.Key] {
			return invalidCourseField(path+".key", "must be unique within items")
		}
		itemKeys[item.Key] = true
		if !slices.Contains([]string{"lecture", "lab", "homework", "project"}, item.Kind) {
			return invalidCourseField(path+".kind", "must be lecture, lab, homework or project")
		}
		if strings.TrimSpace(item.Title) == "" {
			return invalidCourseField(path+".title", "must not be blank")
		}
		if err := validateCourseURL(item.SourceURL, path+".source_url", true); err != nil {
			return err
		}
		if item.SourceURL == "" && !hasMissingLinkNote(course.ReviewNotes, item.Key) {
			return invalidCourseField(path+".source_url", "an empty URL requires a review note starting with ["+item.Key+"] and an explanation")
		}
		if item.GroupKey != "" {
			if _, exists := groups[item.GroupKey]; !exists {
				return invalidCourseField(path+".group_key", "must refer to a key in groups")
			}
			groups[item.GroupKey] = true
		}
	}
	for i, group := range course.Groups {
		if !groups[group.Key] {
			return invalidCourseField(fmt.Sprintf("groups[%d].key", i), "must be referenced by at least one item")
		}
	}
	return nil
}

// validateCourseURL 只检查地址结构，既不访问网络，也不重写课程版本身份 URL。
func validateCourseURL(value, field string, allowEmpty bool) error {
	if value == "" && allowEmpty {
		return nil
	}
	u, err := url.Parse(value)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return invalidCourseField(field, "must be an absolute HTTP or HTTPS URL with a hostname")
	}
	if u.User != nil {
		return invalidCourseField(field, "must not contain a username or password")
	}
	if strings.IndexFunc(value, unicode.IsSpace) >= 0 {
		return invalidCourseField(field, "must not contain unescaped whitespace")
	}
	return nil
}

// hasMissingLinkNote 只确认存在带 key 的非空说明，不判断说明的真实性或充分性。
func hasMissingLinkNote(notes []string, key string) bool {
	prefix := "[" + key + "]"
	for _, note := range notes {
		if strings.HasPrefix(note, prefix) && strings.TrimSpace(strings.TrimPrefix(note, prefix)) != "" {
			return true
		}
	}
	return false
}
