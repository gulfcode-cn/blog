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

// publicValidationError 只提供允许返回给客户端的字段路径和校验规则。
type publicValidationError interface {
	error
	validationDetails() (field, message string)
}

// writeValidationError 用调用方指定的错误码返回 400。未提供公开详情时只返回错误码。
func writeValidationError(w http.ResponseWriter, code string, err error) {
	body := map[string]string{"error": code}
	var invalid publicValidationError
	if errors.As(err, &invalid) {
		body["field"], body["message"] = invalid.validationDetails()
	}
	writeJSON(w, http.StatusBadRequest, body)
}

// writeCourseImportValidationError 让课程解析、校验和保存阶段沿用同一个输入错误码。
func writeCourseImportValidationError(w http.ResponseWriter, err error) {
	writeValidationError(w, "invalid_course_import", err)
}

// writeFriendLinkInputError 区分请求体超限、媒体类型错误和普通输入错误。
func writeFriendLinkInputError(w http.ResponseWriter, err error) {
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "body_too_large"})
	case errors.Is(err, errUnsupportedMediaType):
		writeJSON(w, http.StatusUnsupportedMediaType, map[string]string{"error": "unsupported_media_type"})
	default:
		writeValidationError(w, "invalid_input", err)
	}
}
