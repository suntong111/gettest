package server

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
	"net/http/httptest"
	"testing"
	"webmims-ai-server/internal/task"
)

// TestRoutesRequireAIToken 验证任务接口不会匿名开放。
func TestRoutesRequireAIToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := New(gin.TestMode, task.NewHandler(nil, "secret", zap.NewNop()))
	request := httptest.NewRequest(http.MethodGet, "/internal/ai/tasks/job-1", nil)
	response := httptest.NewRecorder()
	engine.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("期望401，实际%d", response.Code)
	}
}
