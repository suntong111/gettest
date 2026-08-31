package auxiliary

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// TestAllowedCommands 验证只接受原程序和现有Vue使用的四个辅助命令。
func TestAllowedCommands(t *testing.T) {
	allowed := []string{"tt:Wiper|on", "tt:Wiper|off", "tt:IRLamper|on", "tt:IRLamper|off"}
	for _, command := range allowed {
		if !isAllowedCommand(command) {
			t.Fatalf("expected command %q to be allowed", command)
		}
	}
	for _, command := range []string{"", "tt:Wiper", "tt:Wiper|ON", "tt:Reboot|on"} {
		if isAllowedCommand(command) {
			t.Fatalf("expected command %q to be rejected", command)
		}
	}
}

// TestUnsupportedResponseContract 验证设备明确不支持时前端能直接收到具体中文原因。
func TestUnsupportedResponseContract(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	(&Handler{}).writeError(context, ErrAuxiliaryUnsupported)
	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status=%d want=%d", recorder.Code, http.StatusUnprocessableEntity)
	}
	if body := recorder.Body.String(); !strings.Contains(body, "该摄像机不支持当前雨刷或灯光辅助控制") {
		t.Fatalf("unexpected response body: %s", body)
	}
}

// TestNormalizeManufacturer 验证设备表中的厂家历史值会归一化且不会改变命令协议。
func TestNormalizeManufacturer(t *testing.T) {
	tests := map[string]string{
		"hk": "hk", "Hikvision": "hk", "海康": "hk",
		"dh": "dh", "Dahua": "dh", "大华": "dh",
		"zn": "zn", "rtsp": "rtsp", "unknown": "other",
	}
	for input, want := range tests {
		if got := normalizeManufacturer(input); got != want {
			t.Fatalf("manufacturer=%q got=%q want=%q", input, got, want)
		}
	}
}
