package main

import (
	"encoding/json/v2"
	"log"
	"net/http"
)

// writeJSON 统一设置响应头、状态码并编码正文。写入失败时响应可能已部分
// 发送，只记录日志，不再追加第二份错误响应。
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.MarshalWrite(w, value); err != nil {
		log.Printf("write JSON response: %v", err)
	}
}
