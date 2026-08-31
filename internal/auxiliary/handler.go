package auxiliary

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Handler 是POST /webMims/auxiliary独立的Gin Controller。
type Handler struct {
	logic   *Logic
	log     *zap.Logger
	timeout time.Duration
}

// NewHandler 创建辅助控制器。
func NewHandler(logic *Logic, log *zap.Logger, timeout time.Duration) *Handler {
	return &Handler{logic: logic, log: log, timeout: timeout}
}

// Execute 处理POST /webMims/auxiliary并发送ONVIF Device辅助命令。
// @Summary 控制摄像机雨刷或灯光
// @Tags 设备辅助控制
// @Accept json
// @Produce json
// @Param body body CommandRequest true "辅助控制参数"
// @Success 200 {object} map[string]any
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Failure 422 {object} map[string]string
// @Failure 502 {object} map[string]string
// @Failure 504 {object} map[string]string
// @Router /webMims/auxiliary [post]
func (h *Handler) Execute(c *gin.Context) {
	started := time.Now()
	var request CommandRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		h.log.Warn("auxiliary validation failed", zap.String("operator", auxiliaryOperator(c)), zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"msg": "uuid和cmd参数不能为空"})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.timeout)
	defer cancel()
	result, err := h.logic.Execute(ctx, request)
	fields := []zap.Field{
		zap.String("operator", auxiliaryOperator(c)), zap.String("device_uuid", request.UUID),
		zap.String("cmd", request.Cmd), zap.String("manufacturer", result.Manufacturer),
		zap.Duration("duration", time.Since(started)),
	}
	if err != nil {
		if errors.Is(err, ErrAuxiliaryUnsupported) {
			h.log.Warn("auxiliary control unsupported", append(fields, zap.Error(err))...)
			h.writeError(c, err)
			return
		}
		h.log.Error("auxiliary control failed", append(fields, zap.Error(err))...)
		h.writeError(c, err)
		return
	}
	h.log.Info("auxiliary control succeeded", fields...)
	c.JSON(http.StatusOK, gin.H{})
}

// writeError 把参数、设备和ONVIF错误转换为前端可读响应。
func (h *Handler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrInvalidParameter):
		c.JSON(http.StatusBadRequest, gin.H{"msg": "辅助控制命令不合法"})
	case errors.Is(err, ErrDeviceNotFound):
		c.JSON(http.StatusNotFound, gin.H{"msg": "设备不存在"})
	case errors.Is(err, ErrUnsupportedDevice):
		c.JSON(http.StatusConflict, gin.H{"msg": "该设备未配置ONVIF协议"})
	case errors.Is(err, ErrConnectionMissing):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"msg": "设备ONVIF连接信息不完整"})
	case errors.Is(err, context.DeadlineExceeded):
		c.JSON(http.StatusGatewayTimeout, gin.H{"msg": "设备ONVIF请求超时"})
	case errors.Is(err, ErrAuxiliaryUnsupported):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"msg": "该摄像机不支持当前雨刷或灯光辅助控制"})
	case errors.Is(err, ErrONVIFRequest):
		c.JSON(http.StatusBadGateway, gin.H{"msg": "设备ONVIF辅助控制失败"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"msg": "辅助控制失败"})
	}
}

// auxiliaryOperator 返回RBAC中间件写入的当前用户ID。
func auxiliaryOperator(c *gin.Context) string {
	value, _ := c.Get("user_id")
	userID, _ := value.(string)
	return userID
}
