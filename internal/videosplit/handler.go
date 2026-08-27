package videosplit

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Handler 是 /webMims/screen/videoSplit 独立的 Gin Controller。
type Handler struct {
	logic *Logic
	log   *zap.Logger
}

// NewHandler 创建视频分屏配置 Gin 控制器。
func NewHandler(logic *Logic, log *zap.Logger) *Handler { return &Handler{logic: logic, log: log} }

// requestContext 为每次视频分屏数据库操作设置超时边界。
func requestContext(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), 5*time.Second)
}

// writeError 把视频分屏业务错误转换为前端现有的 msg JSON 格式。
func (h *Handler) writeError(c *gin.Context, action string, err error) {
	switch {
	case errors.Is(err, ErrInvalidParameter):
		c.JSON(http.StatusBadRequest, gin.H{"msg": "视频分屏参数错误"})
	case errors.Is(err, ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"msg": "视频分屏配置不存在"})
	case errors.Is(err, ErrMultipleConfigs):
		h.log.Error("video split singleton constraint violated", zap.Error(err))
		c.JSON(http.StatusConflict, gin.H{"msg": "视频分屏配置存在多条，请先清理数据"})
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
