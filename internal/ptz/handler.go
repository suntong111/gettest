package ptz

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Handler 是 POST /webMims/ptz 独立的 Gin Controller。
type Handler struct {
	logic   *Logic
	log     *zap.Logger
	timeout time.Duration
}

// NewHandler 创建云台控制器。
func NewHandler(logic *Logic, log *zap.Logger, timeout time.Duration) *Handler {
	return &Handler{logic: logic, log: log, timeout: timeout}
}

// Move 处理 POST /webMims/ptz，按下时移动，松开时停止。
// @Summary 控制设备云台
// @Tags 设备云台
// @Accept json
// @Produce json
// @Param body body MoveRequest true "云台控制参数"
// @Success 200 {object} map[string]any
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Failure 502 {object} map[string]string
// @Router /webMims/ptz [post]
func (h *Handler) Move(c *gin.Context) {
	started := time.Now()
	var request MoveRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		h.log.Warn("ptz request validation failed", zap.String("operator", ptzOperator(c)), zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"msg": "uuid、cmd和speed参数不能为空"})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.timeout)
	defer cancel()
	result, err := h.logic.Move(ctx, request)
	fields := []zap.Field{
		zap.String("operator", ptzOperator(c)), zap.String("device_uuid", request.UUID),
		zap.String("cmd", request.Cmd), zap.Int("speed", request.Speed),
		zap.Bool("step", request.Step), zap.Bool("stop", request.Stop),
		zap.String("manufacturer", result.Device.Manufacturer),
		zap.Float64("onvif_speed", result.Speed), zap.Duration("duration", time.Since(started)),
	}
	if err != nil {
		h.log.Error("ptz control failed", append(fields, zap.Error(err))...)
		h.writeError(c, err)
		return
	}
	h.log.Info("ptz control succeeded", fields...)
	c.JSON(http.StatusOK, gin.H{})
}

// writeError 把设备查询、协议和 ONVIF 错误转换为前端可读响应。
func (h *Handler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrInvalidParameter):
		c.JSON(http.StatusBadRequest, gin.H{"msg": "云台命令或速度参数不合法"})
	case errors.Is(err, ErrDeviceNotFound):
		c.JSON(http.StatusNotFound, gin.H{"msg": "设备不存在"})
	case errors.Is(err, ErrUnsupportedDevice):
		c.JSON(http.StatusConflict, gin.H{"msg": "该设备未配置ONVIF协议"})
	case errors.Is(err, ErrConnectionMissing):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"msg": "设备ONVIF连接信息不完整"})
	case errors.Is(err, ErrProfileUnavailable):
		c.JSON(http.StatusBadGateway, gin.H{"msg": "设备没有可用的ONVIF媒体Profile"})
	case errors.Is(err, context.DeadlineExceeded):
		c.JSON(http.StatusGatewayTimeout, gin.H{"msg": "设备ONVIF请求超时"})
	case errors.Is(err, ErrONVIFRequest):
		c.JSON(http.StatusBadGateway, gin.H{"msg": "设备ONVIF云台控制失败"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"msg": "云台控制失败"})
	}
}

// ptzOperator 返回 RBAC 中间件写入的当前用户 ID。
func ptzOperator(c *gin.Context) string {
	value, _ := c.Get("user_id")
	userID, _ := value.(string)
	return userID
}
