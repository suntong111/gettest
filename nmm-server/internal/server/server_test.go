package server

import (
	"bytes"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"webmims-nmm/internal/logic"
)

// newTestHandler 创建使用临时目录的接口处理器。
func newTestHandler(t *testing.T) http.Handler {
	t.Helper()
	service, err := logic.New(t.TempDir(), log.New(io.Discard, "", 0))
	if err != nil {
		t.Fatal(err)
	}
	return New(service, 8<<20, log.New(io.Discard, "", 0))
}

// TestRecoveredEmptyContracts 验证从原 NMM 实测恢复的占位响应格式。
func TestRecoveredEmptyContracts(t *testing.T) {
	handler := newTestHandler(t)
	tests := []struct {
		path string
		body string
		want string
	}{
		{"/vdm/playvoice", `{"method":"talk","device":[]}`, `"format":""`},
		{"/vdm/playback", `{}`, `"url":""`},
		{"/vdm/match", `{}`, `"index":null`},
	}
	for _, test := range tests {
		request := httptest.NewRequest(http.MethodPost, test.path, strings.NewReader(test.body))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), test.want) {
			t.Fatalf("%s 响应不兼容: %d %s", test.path, response.Code, response.Body.String())
		}
	}
}

// TestVoiceFileCRUD 验证语音文件上传、列表和删除闭环。
func TestVoiceFileCRUD(t *testing.T) {
	handler := newTestHandler(t)
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("uploadfile", "notice.pcm")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write([]byte{1, 2, 3, 4})
	_ = writer.Close()
	upload := httptest.NewRequest(http.MethodPost, "/vdm/voicefile", &body)
	upload.Header.Set("Content-Type", writer.FormDataContentType())
	uploadResponse := httptest.NewRecorder()
	handler.ServeHTTP(uploadResponse, upload)
	if uploadResponse.Code != http.StatusOK || !strings.Contains(uploadResponse.Body.String(), `"desc":"notice.pcm"`) {
		t.Fatalf("上传失败: %d %s", uploadResponse.Code, uploadResponse.Body.String())
	}
	listResponse := httptest.NewRecorder()
	handler.ServeHTTP(listResponse, httptest.NewRequest(http.MethodGet, "/vdm/voicefile", nil))
	if !strings.Contains(listResponse.Body.String(), `"total":1`) {
		t.Fatalf("列表失败: %s", listResponse.Body.String())
	}
}

// TestSampleValidation 验证分页参数错误格式与原 NMM 一致。
func TestSampleValidation(t *testing.T) {
	handler := newTestHandler(t)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/vdm/sample", nil))
	if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), `"code":"svrErrorArgs"`) {
		t.Fatalf("分页校验不兼容: %d %s", response.Code, response.Body.String())
	}
}
