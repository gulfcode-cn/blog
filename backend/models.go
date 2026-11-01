package main

// CourseEdition 是一个具体课程版本；JSON 标签保持现有前端接口约定。
type CourseEdition struct {
	ID           int    `json:"id"`
	CourseName   string `json:"course_name"`
	EditionLabel string `json:"edition_label"`
	SourceURL    string `json:"source_url"`
}

// CourseItem 是课程版本中的一个学习项。
// 数据库列为 course_edition_id，JSON 仍叫 edition_id，两者不必同名。
type CourseItem struct {
	ID              int    `json:"id"`
	CourseEditionID int    `json:"edition_id"`
	Kind            string `json:"kind"`
	Title           string `json:"title"`
	Status          string `json:"status"`
	Position        int    `json:"position"`
}
