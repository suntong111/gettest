package screenasset

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// TestUploadAndRead 验证前端响应外层、安全随机名和静态读取链路。
func TestUploadAndRead(t *testing.T) {
	gin.SetMode(gin.TestMode)
	directory := t.TempDir()
	handler := NewHandler(NewLogic(directory), zap.NewNop())
	engine := gin.New()
	engine.POST("/webMims/upload", func(c *gin.Context) { c.Set("user_id", "test"); handler.Upload(c) })
	engine.GET("/webMims/photos/screen/:name", handler.File)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("uploadfile", "../../unsafe.png")
	if err != nil {
		t.Fatal(err)
	}
	// DetectContentType 所需的真实 PNG 文件头；存储逻辑不信任扩展名。
	if _, err := part.Write([]byte("\x89PNG\r\n\x1a\n" + strings.Repeat("x", 32))); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/webMims/upload", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response := httptest.NewRecorder()
	engine.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("upload status=%d body=%s", response.Code, response.Body.String())
	}
	var result UploadResult
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	name := strings.TrimPrefix(result.Data, "/webMims/photos/screen/")
	if !safeAssetName.MatchString(name) || strings.Contains(result.Data, "unsafe") {
		t.Fatalf("unsafe upload response: %q", result.Data)
	}
	if _, err := os.Stat(directory + string(os.PathSeparator) + name); err != nil {
		t.Fatalf("stored file missing: %v", err)
	}
	getResponse := httptest.NewRecorder()
	engine.ServeHTTP(getResponse, httptest.NewRequest(http.MethodGet, result.Data, nil))
	if getResponse.Code != http.StatusOK || getResponse.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("read status=%d headers=%v", getResponse.Code, getResponse.Header())
	}
}

// TestUploadRejectsSVG 验证可执行 SVG 不会进入公开静态目录。
func TestUploadRejectsSVG(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewHandler(NewLogic(t.TempDir()), zap.NewNop())
	engine := gin.New()
	engine.POST("/webMims/upload", handler.Upload)
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, _ := writer.CreateFormFile("uploadfile", "attack.svg")
	_, _ = part.Write([]byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`))
	_ = writer.Close()
	request := httptest.NewRequest(http.MethodPost, "/webMims/upload", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response := httptest.NewRecorder()
	engine.ServeHTTP(response, request)
	if response.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}
