package systemset

import (
	"context"
	"errors"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
	"time"
)

// Handler 是系统设置页面缺失接口的独立 Gin Controller。
type Handler struct {
	logic     *Logic
	log       *zap.Logger
	voiceDir  string
	manualDir string
}

// NewHandler 创建系统设置控制器并绑定受控文件目录。
func NewHandler(logic *Logic, log *zap.Logger) *Handler {
	return &Handler{logic: logic, log: log, voiceDir: "data/voice", manualDir: "data/manual"}
}

// requestContext 为每次系统设置数据库操作设置超时。
func requestContext(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), 15*time.Second)
}

// writeError 把系统设置业务错误转换为前端 msg 格式。
func (h *Handler) writeError(c *gin.Context, action string, err error) {
	switch {
	case errors.Is(err, ErrInvalidParameter):
		c.JSON(http.StatusBadRequest, gin.H{"msg": "系统设置参数错误"})
	case errors.Is(err, ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"msg": "配置或文件不存在"})
	case errors.Is(err, ErrMultipleConfigs):
		c.JSON(http.StatusConflict, gin.H{"msg": "单例配置存在多条，请先清理数据"})
	default:
		h.log.Error(action+" failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"msg": "服务繁忙"})
	}
}

// operator 返回 RBAC 写入的当前用户 ID。
func operator(c *gin.Context) string { v, _ := c.Get("user_id"); id, _ := v.(string); return id }
