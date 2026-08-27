package behaviorjob

import (
	"context"
	"crypto/md5"
	"crypto/rand"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/use-go/onvif"
	"github.com/use-go/onvif/media"
)

const maxPhotoBytes = 10 << 20

var safePhotoName = regexp.MustCompile(`^[a-f0-9]{32}\.(?:jpg|png)$`)

// ONVIFCapturer 通过标准 ONVIF Media Profile 获取 Snapshot URI 并下载真实图片。
type ONVIFCapturer struct{ timeout time.Duration }

// NewONVIFCapturer 创建带整体 HTTP 超时的抓图客户端。
func NewONVIFCapturer(timeout time.Duration) *ONVIFCapturer { return &ONVIFCapturer{timeout: timeout} }

// Capture 获取首个视频 Profile 的 Snapshot URI，并支持 Basic 和 Digest 鉴权下载。
func (c *ONVIFCapturer) Capture(ctx context.Context, connection DeviceConnection) ([]byte, string, error) {
	ports := []int{connection.Port}
	// 历史设备表有时把 RTSP 554 写在通用 port 字段；ONVIF Device Service 通常仍在 80。
	if connection.Port == 554 {
		ports = append(ports, 80)
	}
	var lastErr error
	for _, port := range ports {
		body, contentType, err := c.captureAtPort(ctx, connection, port)
		if err == nil {
			return body, contentType, nil
		}
		lastErr = err
		if ctx.Err() != nil {
			break
		}
	}
	return nil, "", lastErr
}

// captureAtPort 在指定 ONVIF 端口完成服务发现、URI 获取和图片下载。
func (c *ONVIFCapturer) captureAtPort(ctx context.Context, connection DeviceConnection, port int) ([]byte, string, error) {
	httpClient := &http.Client{Timeout: c.timeout}
	device, err := onvif.NewDevice(onvif.DeviceParams{
		Xaddr:    net.JoinHostPort(connection.IP, strconv.Itoa(port)),
		Username: connection.UserName, Password: connection.Password, HttpClient: httpClient,
	})
	if err != nil {
		return nil, "", fmt.Errorf("连接 ONVIF 设备失败: %w", err)
	}
	profilesBody, err := callONVIF(ctx, device, media.GetProfiles{})
	if err != nil {
		return nil, "", fmt.Errorf("读取 Media Profile 失败: %w", err)
	}
	var profilesEnvelope struct {
		Body struct {
			Response media.GetProfilesResponse `xml:"GetProfilesResponse"`
		} `xml:"Body"`
	}
	if err := xml.Unmarshal(profilesBody, &profilesEnvelope); err != nil {
		return nil, "", fmt.Errorf("解析 Media Profile 失败: %w", err)
	}
	profiles := profilesEnvelope.Body.Response
	if len(profiles.Profiles) == 0 {
		return nil, "", fmt.Errorf("设备没有 Media Profile")
	}
	profileToken := profiles.Profiles[0].Token
	for _, profile := range profiles.Profiles {
		if strings.TrimSpace(string(profile.VideoEncoderConfiguration.Token)) != "" {
			profileToken = profile.Token
			break
		}
	}
	snapshotBody, err := callONVIF(ctx, device, media.GetSnapshotUri{ProfileToken: profileToken})
	if err != nil {
		return nil, "", fmt.Errorf("读取 Snapshot URI 失败: %w", err)
	}
	var snapshotEnvelope struct {
		Body struct {
			Response media.GetSnapshotUriResponse `xml:"GetSnapshotUriResponse"`
		} `xml:"Body"`
	}
	if err := xml.Unmarshal(snapshotBody, &snapshotEnvelope); err != nil {
		return nil, "", fmt.Errorf("解析 Snapshot URI 失败: %w", err)
	}
	result := snapshotEnvelope.Body.Response
	snapshotURL := strings.TrimSpace(string(result.MediaUri.Uri))
	parsed, err := url.Parse(snapshotURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") ||
		!strings.EqualFold(parsed.Hostname(), connection.IP) {
		return nil, "", fmt.Errorf("设备返回了不安全的 Snapshot URI")
	}
	return fetchSnapshot(ctx, httpClient, parsed, connection.UserName, connection.Password)
}

// callONVIF 发送 SOAP 请求并有界读取响应，避免引入 SDK 辅助包的额外依赖。
func callONVIF(ctx context.Context, device *onvif.Device, request any) ([]byte, error) {
	response, err := device.CallMethod(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("ONVIF HTTP 状态 %d", response.StatusCode)
	}
	if strings.Contains(string(body), "<Fault") || strings.Contains(string(body), ":Fault") {
		return nil, fmt.Errorf("摄像机返回 ONVIF SOAP Fault")
	}
	return body, nil
}

// fetchSnapshot 首先尝试 Basic 鉴权，收到 Digest challenge 后按 RFC 兼容格式重试。
func fetchSnapshot(ctx context.Context, client *http.Client, target *url.URL, username, password string) ([]byte, string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return nil, "", err
	}
	request.SetBasicAuth(username, password)
	response, err := client.Do(request)
	if err != nil {
		return nil, "", err
	}
	if response.StatusCode == http.StatusUnauthorized && strings.HasPrefix(strings.ToLower(response.Header.Get("WWW-Authenticate")), "digest ") {
		challenge := response.Header.Get("WWW-Authenticate")
		response.Body.Close()
		request, err = http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
		if err != nil {
			return nil, "", err
		}
		authorization, err := digestAuthorization(challenge, username, password, request.Method, request.URL.RequestURI())
		if err != nil {
			return nil, "", err
		}
		request.Header.Set("Authorization", authorization)
		response, err = client.Do(request)
		if err != nil {
			return nil, "", err
		}
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, "", fmt.Errorf("抓图 HTTP 状态 %d", response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxPhotoBytes+1))
	if err != nil {
		return nil, "", err
	}
	if len(body) == 0 || len(body) > maxPhotoBytes {
		return nil, "", fmt.Errorf("抓图大小无效")
	}
	contentType := http.DetectContentType(body)
	if contentType != "image/jpeg" && contentType != "image/png" {
		return nil, "", fmt.Errorf("抓图格式 %s 不受支持", contentType)
	}
	return body, contentType, nil
}

// digestAuthorization 根据设备 challenge 生成 MD5/qop=auth Digest 请求头。
func digestAuthorization(challenge, username, password, method, uri string) (string, error) {
	values := parseDigestValues(strings.TrimSpace(challenge[len("Digest "):]))
	realm, nonce := values["realm"], values["nonce"]
	if realm == "" || nonce == "" {
		return "", fmt.Errorf("Digest challenge 缺少 realm 或 nonce")
	}
	algorithm := strings.ToUpper(values["algorithm"])
	if algorithm != "" && algorithm != "MD5" {
		return "", fmt.Errorf("Digest 算法 %s 不受支持", algorithm)
	}
	cnonceBytes := make([]byte, 8)
	if _, err := rand.Read(cnonceBytes); err != nil {
		return "", err
	}
	cnonce := hex.EncodeToString(cnonceBytes)
	ha1 := md5Hex(username + ":" + realm + ":" + password)
	ha2 := md5Hex(method + ":" + uri)
	qop := ""
	for _, item := range strings.Split(values["qop"], ",") {
		if strings.TrimSpace(item) == "auth" {
			qop = "auth"
			break
		}
	}
	response := ""
	if qop == "auth" {
		response = md5Hex(ha1 + ":" + nonce + ":00000001:" + cnonce + ":auth:" + ha2)
	} else {
		response = md5Hex(ha1 + ":" + nonce + ":" + ha2)
	}
	parts := []string{
		`username="` + username + `"`, `realm="` + realm + `"`, `nonce="` + nonce + `"`,
		`uri="` + uri + `"`, `response="` + response + `"`, `algorithm=MD5`,
	}
	if qop == "auth" {
		parts = append(parts, `qop=auth`, `nc=00000001`, `cnonce="`+cnonce+`"`)
	}
	if opaque := values["opaque"]; opaque != "" {
		parts = append(parts, `opaque="`+opaque+`"`)
	}
	return "Digest " + strings.Join(parts, ", "), nil
}

// parseDigestValues 解析带引号逗号的 Digest challenge 参数。
func parseDigestValues(raw string) map[string]string {
	result := make(map[string]string)
	start, quoted := 0, false
	parts := make([]string, 0)
	for index, character := range raw {
		if character == '"' {
			quoted = !quoted
		} else if character == ',' && !quoted {
			parts = append(parts, raw[start:index])
			start = index + 1
		}
	}
	parts = append(parts, raw[start:])
	for _, part := range parts {
		key, value, ok := strings.Cut(part, "=")
		if ok {
			result[strings.ToLower(strings.TrimSpace(key))] = strings.Trim(strings.TrimSpace(value), `"`)
		}
	}
	return result
}

// md5Hex 返回 Digest 协议要求的小写 MD5 十六进制文本。
func md5Hex(value string) string {
	sum := md5.Sum([]byte(value))
	return hex.EncodeToString(sum[:])
}

// FilePhotoStorage 把抓图保存到受控目录，并只允许随机文件名读取。
type FilePhotoStorage struct{ directory string }

// NewFilePhotoStorage 创建抓图目录存储。
func NewFilePhotoStorage(directory string) *FilePhotoStorage {
	return &FilePhotoStorage{directory: directory}
}

// Save 校验图片类型、生成随机文件名并原子落盘。
func (s *FilePhotoStorage) Save(body []byte, contentType string) (string, error) {
	if len(body) == 0 || len(body) > maxPhotoBytes {
		return "", fmt.Errorf("抓图大小无效")
	}
	extension := ".jpg"
	if contentType == "image/png" {
		extension = ".png"
	} else if contentType != "image/jpeg" {
		return "", fmt.Errorf("抓图类型无效")
	}
	if err := os.MkdirAll(s.directory, 0o755); err != nil {
		return "", err
	}
	id := make([]byte, 16)
	if _, err := rand.Read(id); err != nil {
		return "", err
	}
	name := hex.EncodeToString(id) + extension
	temp, err := os.CreateTemp(s.directory, ".capture-*")
	if err != nil {
		return "", err
	}
	tempName := temp.Name()
	defer os.Remove(tempName)
	if err := temp.Chmod(0o640); err != nil {
		temp.Close()
		return "", err
	}
	if _, err := temp.Write(body); err != nil {
		temp.Close()
		return "", err
	}
	if err := temp.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(tempName, filepath.Join(s.directory, name)); err != nil {
		return "", err
	}
	return name, nil
}

// Open 只读取随机生成的 jpg/png 文件并限制最大响应大小。
func (s *FilePhotoStorage) Open(name string) ([]byte, string, error) {
	if !safePhotoName.MatchString(name) {
		return nil, "", os.ErrNotExist
	}
	body, err := os.ReadFile(filepath.Join(s.directory, name))
	if err != nil {
		return nil, "", err
	}
	if len(body) == 0 || len(body) > maxPhotoBytes {
		return nil, "", fmt.Errorf("抓图文件大小无效")
	}
	return body, http.DetectContentType(body), nil
}
