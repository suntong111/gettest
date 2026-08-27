package screenconfig

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Handler 是 /webMims/screenConfigFile 独立的 Gin Controller。
type Handler struct {
	logic *Logic
	log   *zap.Logger
}

// NewHandler 创建组态文件 Gin 控制器。
func NewHandler(logic *Logic, log *zap.Logger) *Handler { return &Handler{logic: logic, log: log} }

// requestContext 为组态文件的数据库操作设置超时边界。
func requestContext(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), 5*time.Second)
}

// writeError 把组态文件业务错误转换为前端能够识别的 msg JSON。
func (h *Handler) writeError(c *gin.Context, action string, err error) {
	switch {
	case errors.Is(err, ErrInvalidFileName), errors.Is(err, ErrInvalidJSON):
		c.JSON(http.StatusBadRequest, gin.H{"msg": "组态文件参数错误"})
	case errors.Is(err, ErrPlaceNotFound):
		c.JSON(http.StatusNotFound, gin.H{"msg": "区域不存在"})
	case errors.Is(err, ErrConfigNotFound):
		c.JSON(http.StatusNotFound, gin.H{"msg": "组态文件不存在"})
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
