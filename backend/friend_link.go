package main

import (
	"encoding/json/v2"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/idna"
)

const maxFriendLinkBytes = 8 << 10

var errFriendSiteExists = errors.New("friend site already exists")
var errFriendLinkMediaType = errors.New("expected application/json")

// preparedFriendLink 将可保存的资料与服务端计算的结果分开，客户端不能提交后两个字段。
type preparedFriendLink struct {
	Input           friendLinkImport
	SiteKey         string
	NeedsHostReview bool
}

type friendLinkValidationError struct {
	Field   string
	Message string
}

func (err *friendLinkValidationError) Error() string {
	return err.Field + ": " + err.Message
}

func invalidFriendField(field, message string) error {
	return &friendLinkValidationError{Field: field, Message: message}
}

// readFriendLinkBody 在解析友链资料或管理操作之前统一限制正文类型和大小。
func readFriendLinkBody(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	mediaType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" || len(r.Header.Values("Content-Type")) != 1 {
		return nil, errFriendLinkMediaType
	}
	if charset, ok := params["charset"]; ok && !strings.EqualFold(charset, "utf-8") {
		return nil, errFriendLinkMediaType
	}

	body := http.MaxBytesReader(w, r.Body, maxFriendLinkBytes)
	defer body.Close()
	return io.ReadAll(body)
}

// readFriendLinkInput 读取站长和访客共用的资料。
func readFriendLinkInput(w http.ResponseWriter, r *http.Request) (preparedFriendLink, error) {
	data, err := readFriendLinkBody(w, r)
	if err != nil {
		return preparedFriendLink{}, err
	}

	// 用指针区分顶层 null 和对象。json/v2 默认拒绝重复键、额外 JSON 和无效 UTF-8。
	var input *friendLinkImport
	if err := json.Unmarshal(data, &input, json.RejectUnknownMembers(true)); err != nil || input == nil {
		// 只指出已知字段，不把原始解析错误或客户端自造的字段名写入响应。
		var typeErr *json.SemanticError
		if errors.As(err, &typeErr) {
			switch field := strings.TrimPrefix(string(typeErr.JSONPointer), "/"); field {
			case "name", "url", "friend_url", "icon_url":
				return preparedFriendLink{}, invalidFriendField(field, "must be a string")
			}
		}
		return preparedFriendLink{}, invalidFriendField("$", "expected one JSON object with valid friend link fields")
	}
	return prepareFriendLink(*input)
}

// readFriendApplication 只在访客申请时要求提供友链页，站长可以单向推荐。
func readFriendApplication(w http.ResponseWriter, r *http.Request) (preparedFriendLink, error) {
	link, err := readFriendLinkInput(w, r)
	if err != nil {
		return preparedFriendLink{}, err
	}
	if link.Input.FriendURL == nil {
		return preparedFriendLink{}, invalidFriendField("friend_url", "is required")
	}
	return link, nil
}

// prepareFriendLink 在去掉首尾空白之前检查控制字符，避免换行、制表符等被静默删除。
func prepareFriendLink(input friendLinkImport) (preparedFriendLink, error) {
	for _, field := range []struct {
		name  string
		value *string
	}{
		{"name", &input.Name}, {"url", &input.URL},
		{"friend_url", input.FriendURL}, {"icon_url", input.IconURL},
	} {
		if field.value == nil {
			continue
		}
		if !utf8.ValidString(*field.value) || strings.IndexFunc(*field.value, unicode.IsControl) >= 0 {
			return preparedFriendLink{}, invalidFriendField(field.name, "must be valid UTF-8 without control characters")
		}
	}
	input.Name = strings.TrimSpace(input.Name)
	input.URL = strings.TrimSpace(input.URL)
	input.FriendURL = trimOptionalFriendURL(input.FriendURL)
	input.IconURL = trimOptionalFriendURL(input.IconURL)
	if length := utf8.RuneCountInString(input.Name); length < 1 || length > 30 {
		return preparedFriendLink{}, invalidFriendField("name", "must contain 1 to 30 Unicode code points")
	}

	home, err := parseFriendURL("url", input.URL)
	if err != nil {
		return preparedFriendLink{}, err
	}
	link := preparedFriendLink{Input: input, SiteKey: friendSiteKey(home)}
	if input.FriendURL != nil {
		page, err := parseFriendURL("friend_url", *input.FriendURL)
		if err != nil {
			return preparedFriendLink{}, err
		}
		link.NeedsHostReview = page.Host != home.Host
	}
	if input.IconURL != nil {
		if _, err := parseFriendURL("icon_url", *input.IconURL); err != nil {
			return preparedFriendLink{}, err
		}
	}
	return link, nil
}

// friendSiteKey 用校验后的主页去重，保留路径大小写和内部的斜杠，不改写跳转地址。
func friendSiteKey(home *url.URL) string {
	path := home.EscapedPath()
	if home.RawPath != "" && home.RawPath != path {
		// 中文和 %2F 混写时，EscapedPath 会从已解码的 Path 重建路径，把 %2F 变成 /。
		// 保留原有的百分号，只转义其余文本。url.Parse 已确保每个百分号后面有两个十六进制数。
		parts := strings.Split(home.RawPath, "%")
		for i, part := range parts {
			parts[i] = (&url.URL{Path: part}).EscapedPath()
		}
		path = strings.Join(parts, "%")
	}
	return home.Host + strings.TrimRight(path, "/")
}

func trimOptionalFriendURL(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

// parseFriendURL 只检查地址格式，返回值的 Host 统一为不带端口的 ASCII 域名。全程不访问站外。
func parseFriendURL(field, raw string) (*url.URL, error) {
	if raw == "" || len(raw) > 2048 {
		return nil, invalidFriendField(field, "must contain 1 to 2048 bytes")
	}
	if strings.IndexFunc(raw, unicode.IsSpace) >= 0 {
		return nil, invalidFriendField(field, "must not contain unescaped whitespace")
	}
	// url.Parse 不检查查询串内的百分号转义。解码结果只供检查，不能拿来拆分 URL。
	decoded, err := url.PathUnescape(raw)
	if err != nil || strings.Contains(decoded, `\`) || strings.IndexFunc(decoded, unicode.IsControl) >= 0 {
		return nil, invalidFriendField(field, "must not contain invalid escapes, backslashes or control characters")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" {
		return nil, invalidFriendField(field, "must be an absolute HTTPS URL with a hostname")
	}
	if u.User != nil {
		return nil, invalidFriendField(field, "must not contain a username or password")
	}
	if port := u.Port(); strings.HasSuffix(u.Host, ":") || (port != "" && port != "443") {
		return nil, invalidFriendField(field, "must omit the port or use port 443")
	}
	if field == "url" && strings.ContainsAny(raw, "?#") {
		return nil, invalidFriendField(field, "must not contain a query or fragment")
	}
	host, err := idna.Lookup.ToASCII(u.Hostname())
	host = strings.TrimSuffix(host, ".")
	if err != nil || strings.ContainsAny(u.Host, "[]") || !validFriendDomain(host) {
		return nil, invalidFriendField(field, "must use a domain name other than localhost or an IP address")
	}
	u.Host = host
	return u, nil
}

// 浏览器还会把 127.1、0x7f.1 等写法解析为 IP，因此一并排除数字结尾的主机名。
var numericHostEnd = regexp.MustCompile(`\.(?:[0-9]+|0x[0-9a-f]*)$`)

func validFriendDomain(host string) bool {
	if len(host) > 253 || !strings.Contains(host, ".") {
		return false
	}
	if strings.HasSuffix(host, ".localhost") || numericHostEnd.MatchString(host) {
		return false
	}
	for label := range strings.SplitSeq(host, ".") {
		if len(label) == 0 || len(label) > 63 {
			return false
		}
	}
	return true
}
