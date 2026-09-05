// Package server 注册独立AI服务的Gin路由。
package server

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"webmims-ai-server/internal/ingest"
	"webmims-ai-server/internal/task"
)

// New 创建独立AI服务路由，不向根WebMims Gin注入任何接口。
// hub 负责接收算法程序推送的检测结果并落库/广播；sse 负责把告警实时推送给前端。
func New(mode string, handler *task.Handler, hub *ingest.Hub, sse *ingest.SSEHub) *gin.Engine {
	gin.SetMode(mode)
	engine := gin.New()
	engine.Use(gin.Recovery())
	// GET /health供部署系统检查ai-server进程是否可接收请求。
	engine.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	group := engine.Group("/internal/ai")
	// POST /internal/ai/tasks供WebMims启动服务器或开发板分析任务。
	group.POST("/tasks", handler.Start)
	// GET /internal/ai/tasks/:jobId查询本进程已成功编排的任务。
	group.GET("/tasks/:jobId", handler.Get)
	// DELETE /internal/ai/tasks/:jobId只停止指定任务，不重启ZLM。
	group.DELETE("/tasks/:jobId", handler.Stop)
	// POST /internal/ai/detections 接收算法程序推送的检测结果帧（与 mims WsMsg 同构），触发二判与告警。
	group.POST("/detections", hub.HandleDetection)
	// GET /internal/ai/alarms/stream 以 SSE 向前端实时推送告警广播。
	group.GET("/alarms/stream", sse.Register)
	return engine
}
