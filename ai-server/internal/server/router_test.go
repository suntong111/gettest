package server

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
	"net/http/httptest"
	"testing"
	"webmims-ai-server/internal/ingest"
	"webmims-ai-server/internal/task"
)

// TestRoutesDoNotRequireAIToken 验证任务接口不再要求X-AI-Token并进入业务参数校验。
func TestRoutesDoNotRequireAIToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	hub := ingest.NewHub(nil, nil, nil, zap.NewNop(), 82)
	engine := New(gin.TestMode, task.NewHandler(nil, zap.NewNop()), hub, ingest.NewSSEHub())
	request := httptest.NewRequest(http.MethodPost, "/internal/ai/tasks", nil)
	response := httptest.NewRecorder()
	engine.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("无Token请求应进入参数校验并返回400，实际%d", response.Code)
	}
}
