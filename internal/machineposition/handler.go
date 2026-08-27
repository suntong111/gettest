package machineposition

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Handler 是 GET /webMims/position/machinePosition 独立的 Gin Controller。
type Handler struct {
	logic *Logic
	log   *zap.Logger
}

// NewHandler 创建采煤机位置控制器。
func NewHandler(logic *Logic, log *zap.Logger) *Handler { return &Handler{logic: logic, log: log} }

// requestContext 为位置关系和设备关联查询设置超时边界。
func requestContext(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), 5*time.Second)
}

// writeError 把位置业务错误映射为前端现有 msg JSON。
func (h *Handler) writeError(c *gin.Context, err error) {
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"msg": "暂无采煤机位置数据"})
		return
	}
	h.log.Error("machine position query failed", zap.Error(err))
	c.JSON(http.StatusInternalServerError, gin.H{"msg": "服务繁忙"})
}

// operator 返回 RBAC 中间件写入的当前用户 ID。
func operator(c *gin.Context) string {
	value, _ := c.Get("user_id")
	userID, _ := value.(string)
	return userID
}
