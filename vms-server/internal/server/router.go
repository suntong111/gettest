// Package server 装配VMS路由、鉴权和请求日志。
package server

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"webmims-vms/internal/live"
)

// NewRouter 创建与原服务/vms前缀兼容的HTTP路由。
func NewRouter(handler *live.Handler, service *live.Service, log *zap.Logger, requireSubjectSaas bool) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery(), requestLogger(log))
	group := router.Group("/vms")
	group.GET("/debug/test", func(c *gin.Context) { c.Status(http.StatusOK) })
	secured := group.Group("")
	secured.Use(subjectSaasAuth(requireSubjectSaas))
	secured.POST("/live", handler.OpenLive)
	secured.DELETE("/live", handler.CloseLive)
	secured.POST("/video", handler.OpenVideo)
	secured.DELETE("/video", handler.CloseVideo)
	secured.POST("/analysis", handler.OpenAnalysis)
	secured.DELETE("/analysis", handler.CloseAnalysis)
	secured.GET("/status", handler.Status)
	return router
}

// subjectSaasAuth 复现原Swagger声明的X-Subject-Saas apiKey鉴权。
func subjectSaasAuth(required bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		if required && strings.TrimSpace(c.GetHeader("X-Subject-Saas")) == "" {
			c.JSON(http.StatusUnauthorized, live.ErrorResponse{Code: "vmsUnauthorized", Msg: "缺少X-Subject-Saas"})
			c.Abort()
			return
		}
		c.Next()
	}
}

// requestLogger 为每个VMS接口写入zap访问日志。
func requestLogger(log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		started := time.Now()
		c.Next()
		log.Info("vms http request", zap.String("method", c.Request.Method), zap.String("path", c.Request.URL.Path), zap.Int("status", c.Writer.Status()), zap.Duration("latency", time.Since(started)))
	}
}
