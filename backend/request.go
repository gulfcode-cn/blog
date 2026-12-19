package main

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
)

var errUnsupportedMediaType = errors.New("expected application/json")

// hasAdminOrigin 按服务端配置核对管理页来源，代理后的 Go 地址可能与浏览器所见的地址不同。
func (app *application) hasAdminOrigin(r *http.Request) bool {
	origins := r.Header.Values("Origin")
	return len(origins) == 1 && origins[0] != "" && origins[0] != "null" && origins[0] == app.adminOrigin
}

// readJSONBody 检查 Content-Type，按调用方指定的字节上限读取正文。JSON 解析交给调用方。
func readJSONBody(w http.ResponseWriter, r *http.Request, maxBytes int64) ([]byte, error) {
	mediaType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" || len(r.Header.Values("Content-Type")) != 1 {
		return nil, errUnsupportedMediaType
	}
	if charset, ok := params["charset"]; ok && !strings.EqualFold(charset, "utf-8") {
		return nil, errUnsupportedMediaType
	}

	body := http.MaxBytesReader(w, r.Body, maxBytes)
	defer body.Close()
	return io.ReadAll(body)
}
