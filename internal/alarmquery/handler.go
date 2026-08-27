package alarmquery

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Handler is the Gin controller for the independent alarmQuery MVC module.
type Handler struct {
	logic *Logic
	log   *zap.Logger
}

// NewHandler creates the alarmQuery controller and injects only its Logic layer.
func NewHandler(logic *Logic, log *zap.Logger) *Handler { return &Handler{logic: logic, log: log} }

// requestContext gives every alarmQuery operation a bounded database execution time.
func requestContext(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), 10*time.Second)
}

// writeError maps Logic and Repository errors to the JSON format already handled by Vue.
func (h *Handler) writeError(c *gin.Context, action string, err error) {
	switch {
	case errors.Is(err, ErrInvalidParameter):
		c.JSON(http.StatusBadRequest, gin.H{"msg": "报警参数错误"})
	case errors.Is(err, ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"msg": "报警记录不存在"})
	default:
		h.log.Error(action+" failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"msg": "服务繁忙"})
	}
}

// operator returns the authenticated user ID populated by the RBAC middleware.
func operator(c *gin.Context) string {
	value, _ := c.Get("user_id")
	userID, _ := value.(string)
	return userID
}
