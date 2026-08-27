package logmanage

import (
	"context"
	"errors"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
	"time"
)

// Handler 是日志管理页面独立的 Gin Controller。
type Handler struct {
	logic *Logic
	log   *zap.Logger
}

// NewHandler 创建日志管理控制器。
func NewHandler(logic *Logic, log *zap.Logger) *Handler { return &Handler{logic: logic, log: log} }

// requestContext 为日志查询和导出设置超时边界。
func requestContext(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), 15*time.Second)
}

// writeError 把日志业务错误转换为前端 msg 格式。
func (h *Handler) writeError(c *gin.Context, action string, err error) {
	if errors.Is(err, ErrInvalidParameter) {
		c.JSON(http.StatusBadRequest, gin.H{"msg": "日志查询参数错误"})
		return
	}
	h.log.Error(action+" failed", zap.Error(err))
	c.JSON(http.StatusInternalServerError, gin.H{"msg": "服务繁忙"})
}

// operator 返回 RBAC 中间件写入的当前用户 ID。
func operator(c *gin.Context) string { v, _ := c.Get("user_id"); id, _ := v.(string); return id }
