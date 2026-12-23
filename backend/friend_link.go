package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json/v2"
	"errors"
	"math"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/idna"
)

const maxFriendLinkBytes = 8 << 10
const friendIPSecretBytes = 32
const maxFriendRequestsPerMinute = 10
const maxFriendRequestSources = 4096

var errFriendSiteExists = errors.New("friend site already exists")

// preparedFriendLink 保存校验后的资料和服务端根据主页生成的站点标识。
type preparedFriendLink struct {
	friendLinkImport
	SiteKey string
}

type friendLinkValidationError struct {
	Field   string
	Message string
}

func (err *friendLinkValidationError) Error() string {
	return err.Field + ": " + err.Message
}

func (err *friendLinkValidationError) validationDetails() (field, message string) {
	return err.Field, err.Message
}

func invalidFriendField(field, message string) error {
	return &friendLinkValidationError{Field: field, Message: message}
}

// friendIPKey 用规范化后的访客 IP 计算待审申请的来源标识。
func (app *application) friendIPKey(r *http.Request) ([]byte, error) {
	if len(app.friendIPSecret) != friendIPSecretBytes {
		return nil, errors.New("friend application IP secret unavailable")
	}
	peer, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return nil, errors.New("invalid friend application peer address")
	}
	ip := peer.Addr()
	if app.trustProxy {
		ip, err = clientIP(r, ip)
		if err != nil {
			return nil, err
		}
	}
	mac := hmac.New(sha256.New, app.friendIPSecret)
	mac.Write(ip.Unmap().AsSlice())
	return mac.Sum(nil), nil
}

// allowFriendApplication 按最近一分钟内放行的请求计数，拒绝重试不会延长等待时间。
// 拒绝时返回等待秒数。零表示限流表已满，无法为新来源分配计数。
func (app *application) allowFriendApplication(ipKey []byte) (allowed bool, retryAfter int) {
	app.friendRateMu.Lock()
	defer app.friendRateMu.Unlock()
	if app.friendRequests == nil {
		app.friendRequests = make(map[string][]time.Time)
	}

	now := time.Now()
	key := string(ipKey)
	needsSpace := len(app.friendRequests) >= maxFriendRequestSources && len(app.friendRequests[key]) == 0
	if now.Sub(app.friendRateLastCleanup) >= time.Minute || (needsSpace && !now.Before(app.friendRateNextExpiry)) {
		app.cleanIdleFriendSources(now)
	}
	if needsSpace && len(app.friendRequests) >= maxFriendRequestSources {
		return false, 0
	}

	requests := slices.DeleteFunc(app.friendRequests[key], func(at time.Time) bool {
		return now.Sub(at) >= time.Minute
	})
	if len(requests) >= maxFriendRequestsPerMinute {
		// 时间按放行顺序追加，最早的请求满一分钟就能空出一个名额。
		wait := time.Minute - now.Sub(requests[0])
		return false, int(math.Ceil(wait.Seconds()))
	}
	app.friendRequests[key] = append(requests, now)
	return true, 0
}

// cleanIdleFriendSources 由持有 friendRateMu 的调用方执行。最后一次放行满一分钟才回收整个来源。
func (app *application) cleanIdleFriendSources(now time.Time) {
	app.friendRateLastCleanup = now
	// 表满时，在最早可能腾出位置之前无需再次遍历。后续放行只会推迟过期时间。
	app.friendRateNextExpiry = now.Add(time.Minute)
	for key, requests := range app.friendRequests {
		expires := requests[len(requests)-1].Add(time.Minute)
		if !expires.After(now) {
			delete(app.friendRequests, key)
		} else if expires.Before(app.friendRateNextExpiry) {
			app.friendRateNextExpiry = expires
		}
	}
}

// readFriendLinkInput 读取站长和访客共用的资料。
func readFriendLinkInput(w http.ResponseWriter, r *http.Request) (preparedFriendLink, error) {
	data, err := readJSONBody(w, r, maxFriendLinkBytes)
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
	if link.FriendURL == nil {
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
	if input.FriendURL != nil {
		if _, err := parseFriendURL("friend_url", *input.FriendURL); err != nil {
			return preparedFriendLink{}, err
		}
	}
	if input.IconURL != nil {
		if _, err := parseFriendURL("icon_url", *input.IconURL); err != nil {
			return preparedFriendLink{}, err
		}
	}
	return preparedFriendLink{friendLinkImport: input, SiteKey: friendSiteKey(home)}, nil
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
