package video

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Handler 是 POST /webMims/video 独立的 Gin Controller。
type Handler struct {
	logic *Logic
	log   *zap.Logger
}

// NewHandler 创建视频点播控制器。
func NewHandler(logic *Logic, log *zap.Logger) *Handler { return &Handler{logic: logic, log: log} }

// requestContext 为数据库查询和媒体注册设置统一超时边界。
func requestContext(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), 20*time.Second)
}

// writeError 把点播业务错误映射为前端可处理的 JSON。
func (h *Handler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrInvalidParameter):
		c.JSON(http.StatusBadRequest, gin.H{"code": 40003, "message": "unsupported video parameters"})
	case errors.Is(err, ErrDeviceNotFound):
		c.JSON(http.StatusNotFound, gin.H{"code": 40401, "message": "device not found"})
	case errors.Is(err, ErrSourceUnavailable):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"code": 42201, "message": "device video connection is incomplete"})
	case errors.Is(err, ErrVMSNotConfigured):
		c.JSON(http.StatusServiceUnavailable, gin.H{"code": 50301, "message": "vms endpoint is not configured"})
	case errors.Is(err, ErrVMSRequest), errors.Is(err, ErrVMSResponse):
		c.JSON(http.StatusBadGateway, gin.H{"code": 50201, "message": "vms failed to start video"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"code": 50002, "message": "failed to start video"})
	}
}

// Play 处理POST /webMims/video，查询设备后调用独立VMS并适配Vue响应。
// @Summary 点播设备视频
// @Tags 视频点播
// @Accept json
// @Produce json
// @Param body body PlayRequest true "点播参数"
// @Success 200 {object} PlayResponse
// @Failure 400 {object} map[string]any
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]any
// @Failure 418 {object} map[string]string
// @Failure 422 {object} map[string]any
// @Failure 502 {object} map[string]any
// @Failure 503 {object} map[string]any
// @Router /webMims/video [post]
func (h *Handler) Play(c *gin.Context) {
	var request PlayRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		h.log.Warn("video request validation failed", zap.String("operator", operator(c)), zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"code": 40002, "message": "cmd, subType, pushModel and uuid are required"})
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	response, device, streamName, err := h.logic.Play(ctx, request)
	if err != nil {
		h.log.Error("video playback failed", zap.String("operator", operator(c)), zap.String("uuid", request.UUID), zap.String("stream_name", streamName), zap.Error(err))
		h.writeError(c, err)
		return
	}
	h.log.Info("video playback ready", zap.String("operator", operator(c)), zap.String("uuid", device.UUID), zap.String("stream_name", streamName), zap.String("manufacturer", device.Manufacturer), zap.String("device_type", device.DeviceType), zap.String("vms_endpoint", safeEndpoint(device.VMSURL)))
	c.JSON(http.StatusOK, response)
}

// safeEndpoint 仅记录VMS协议、主机和端口，不记录路径、查询参数或设备凭据。
func safeEndpoint(endpoint string) string {
	endpoint = strings.TrimSpace(endpoint)
	if !strings.Contains(endpoint, "://") {
		endpoint = "http://" + endpoint
	}
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return "invalid"
	}
	return parsed.Scheme + "://" + parsed.Host
}

// operator 返回 RBAC 中间件写入的当前用户 ID。
func operator(c *gin.Context) string {
	value, _ := c.Get("user_id")
	userID, _ := value.(string)
	return userID
}
