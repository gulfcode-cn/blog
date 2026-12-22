package main

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"net/netip"
	"strings"
)

var errUnsupportedMediaType = errors.New("expected application/json")

// hasAdminOrigin 按服务端配置核对管理页来源，代理后的 Go 地址可能与浏览器所见的地址不同。
func (app *application) hasAdminOrigin(r *http.Request) bool {
	origins := r.Header.Values("Origin")
	return len(origins) == 1 && origins[0] != "" && origins[0] != "null" && origins[0] == app.adminOrigin
}

// clientIP 仅在启用本机单层代理时读取 Caddy 转发的访客地址。
func clientIP(r *http.Request, peerIP netip.Addr) (netip.Addr, error) {
	if peerIP.Zone() != "" || peerIP.Unmap() != netip.MustParseAddr("127.0.0.1") {
		return netip.Addr{}, errors.New("untrusted proxy address")
	}
	values := r.Header.Values("X-Forwarded-For")
	if len(values) != 1 {
		return netip.Addr{}, errors.New("expected exactly one X-Forwarded-For header")
	}
	ip, err := netip.ParseAddr(values[0])
	if err != nil || ip.Zone() != "" {
		return netip.Addr{}, errors.New("invalid X-Forwarded-For address")
	}
	return ip, nil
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
