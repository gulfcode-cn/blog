package main

import (
	"encoding/json/v2"
	"errors"
	"log"
	"net/http"
)

// writeJSON 统一设置响应头、状态码并编码正文；当前 JSON 响应均禁止缓存。
// 写入失败时响应可能已部分发送，只记录日志，不再追加第二份错误响应。
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.MarshalWrite(w, value); err != nil {
		log.Printf("write JSON response: %v", err)
	}
}

// writeCourseImportValidationError 只公开经过分类的输入错误，不暴露底层数据库错误。
func writeCourseImportValidationError(w http.ResponseWriter, err error) {
	body := map[string]string{"error": "invalid_course_import"}
	var invalid *courseImportValidationError
	if errors.As(err, &invalid) {
		body["field"] = invalid.Field
		body["message"] = invalid.Message
	}
	writeJSON(w, http.StatusBadRequest, body)
}

// writeFriendLinkInputError 让站长录入和下架使用相同的输入错误格式。
func writeFriendLinkInputError(w http.ResponseWriter, err error) {
	var invalid *friendLinkValidationError
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &invalid):
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error":   "invalid_input",
			"field":   invalid.Field,
			"message": invalid.Message,
		})
	case errors.As(err, &tooLarge):
		writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "body_too_large"})
	case errors.Is(err, errUnsupportedMediaType):
		writeJSON(w, http.StatusUnsupportedMediaType, map[string]string{"error": "unsupported_media_type"})
	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_input"})
	}
}
