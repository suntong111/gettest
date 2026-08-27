package preset

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Handler 是GET /webMims/preset独立的Gin Controller。
type Handler struct {
	logic   *Logic
	log     *zap.Logger
	timeout time.Duration
}

// NewHandler 创建预置位列表控制器。
func NewHandler(logic *Logic, log *zap.Logger, timeout time.Duration) *Handler {
	return &Handler{logic: logic, log: log, timeout: timeout}
}

// List 处理GET /webMims/preset并返回前端要求的预置位列表。
// @Summary 查询设备预置位
// @Tags 设备预置位
// @Produce json
// @Param id query string true "设备UUID"
// @Param channel query int true "摄像机通道"
// @Success 200 {object} ListResponse
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 422 {object} map[string]string
// @Failure 502 {object} map[string]string
// @Failure 504 {object} map[string]string
// @Router /webMims/preset [get]
func (h *Handler) List(c *gin.Context) {
	started := time.Now()
	var query ListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		h.log.Warn("preset list validation failed", zap.String("operator", presetOperator(c)), zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"msg": "id和channel参数不能为空"})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.timeout)
	defer cancel()
	result, err := h.logic.List(ctx, query)
	fields := []zap.Field{
		zap.String("operator", presetOperator(c)), zap.String("device_uuid", query.ID),
		zap.Int("channel", query.Channel), zap.String("manufacturer", result.Manufacturer),
		zap.Int("preset_count", result.Response.Total), zap.Duration("duration", time.Since(started)),
	}
	if err != nil {
		h.log.Error("preset list failed", append(fields, zap.Error(err))...)
		h.writeError(c, err)
		return
	}
	h.log.Info("preset list succeeded", fields...)
	c.JSON(http.StatusOK, result.Response)
}

// Move 处理POST /webMims/preset并按原程序语义执行ONVIF GotoPreset。
// @Summary 转到设备预置位
// @Tags 设备预置位
// @Accept json
// @Produce json
// @Param body body MoveRequest true "预置位转到参数"
// @Success 200 {object} map[string]any
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Failure 422 {object} map[string]string
// @Failure 502 {object} map[string]string
// @Failure 504 {object} map[string]string
// @Router /webMims/preset [post]
func (h *Handler) Move(c *gin.Context) {
	started := time.Now()
	var request MoveRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		h.log.Warn("preset move validation failed", zap.String("operator", presetOperator(c)), zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"msg": "channel、uuid、cmd和index参数不能为空"})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.timeout)
	defer cancel()
	result, err := h.logic.MoveToPreset(ctx, request)
	fields := []zap.Field{
		zap.String("operator", presetOperator(c)), zap.String("device_uuid", request.UUID),
		zap.Int("channel", request.Channel), zap.String("cmd", request.Cmd),
		zap.Int("preset_index", result.Index), zap.String("manufacturer", result.Manufacturer),
		zap.Duration("duration", time.Since(started)),
	}
	if err != nil {
		h.log.Error("preset move failed", append(fields, zap.Error(err))...)
		h.writeError(c, err)
		return
	}
	h.log.Info("preset move succeeded", fields...)
	c.JSON(http.StatusOK, gin.H{})
}

// writeError 把参数、设备和ONVIF错误转换为前端可读响应。
func (h *Handler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrInvalidParameter):
		c.JSON(http.StatusBadRequest, gin.H{"msg": "设备UUID或channel参数不合法"})
	case errors.Is(err, ErrDeviceNotFound):
		c.JSON(http.StatusNotFound, gin.H{"msg": "设备不存在"})
	case errors.Is(err, ErrUnsupportedDevice):
		c.JSON(http.StatusConflict, gin.H{"msg": "该设备未配置ONVIF协议"})
	case errors.Is(err, ErrConnectionMissing):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"msg": "设备ONVIF连接信息不完整"})
	case errors.Is(err, ErrProfileUnavailable):
		c.JSON(http.StatusBadGateway, gin.H{"msg": "设备没有可用的ONVIF媒体Profile"})
	case errors.Is(err, ErrPresetNotFound):
		c.JSON(http.StatusNotFound, gin.H{"msg": "预置位不存在"})
	case errors.Is(err, context.DeadlineExceeded):
		c.JSON(http.StatusGatewayTimeout, gin.H{"msg": "设备ONVIF请求超时"})
	case errors.Is(err, ErrONVIFRequest):
		c.JSON(http.StatusBadGateway, gin.H{"msg": "读取设备ONVIF预置位失败"})
	case errors.Is(err, ErrGotoPresetRequest):
		c.JSON(http.StatusBadGateway, gin.H{"msg": "转到设备ONVIF预置位失败"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"msg": "查询预置位失败"})
	}
}

// presetOperator 返回RBAC中间件写入的当前用户ID。
func presetOperator(c *gin.Context) string {
	value, _ := c.Get("user_id")
	userID, _ := value.(string)
	return userID
}
