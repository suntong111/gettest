package screenvideo

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Handler 是大屏视频窗口配置独立的 Gin Controller。
type Handler struct {
	logic *Logic
	log   *zap.Logger
}

// NewHandler 创建大屏视频 Gin 控制器。
func NewHandler(logic *Logic, log *zap.Logger) *Handler { return &Handler{logic: logic, log: log} }

// requestContext 为每次视频窗口数据库操作设置超时边界。
func requestContext(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), 8*time.Second)
}

// writeError 把视频窗口业务错误转换为前端现有的 msg JSON 格式。
func (h *Handler) writeError(c *gin.Context, action string, err error) {
	switch {
	case errors.Is(err, ErrInvalidParameter):
		c.JSON(http.StatusBadRequest, gin.H{"msg": "大屏视频参数错误"})
	case errors.Is(err, ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"msg": "视频窗口配置不存在"})
	case errors.Is(err, ErrDeviceNotFound):
		c.JSON(http.StatusBadRequest, gin.H{"msg": "设备不存在"})
	case errors.Is(err, ErrChannelConflict):
		c.JSON(http.StatusConflict, gin.H{"msg": "该大屏通道已配置视频"})
	default:
		h.log.Error(action+" failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"msg": "服务繁忙"})
	}
}

// operator 返回 RBAC 中间件写入的当前用户 ID。
func operator(c *gin.Context) string {
	value, _ := c.Get("user_id")
	userID, _ := value.(string)
	return userID
}
