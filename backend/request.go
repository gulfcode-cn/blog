package main

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
)

var errUnsupportedMediaType = errors.New("expected application/json")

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
