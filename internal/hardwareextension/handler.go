package hardwareextension

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Handler 是传感器读取和电池配置的 Gin 控制器。
type Handler struct {
	logic *Logic
	log   *zap.Logger
}

// NewHandler 创建外部硬件扩展控制器。
func NewHandler(logic *Logic, log *zap.Logger) *Handler { return &Handler{logic: logic, log: log} }

// DetectorList 处理 GET /webMims/detectorList。
// @Summary 查询传感器清单
// @Tags 传感器
// @Produce json
// @Success 200 {object} DetectorListResult
// @Router /webMims/detectorList [get]
func (h *Handler) DetectorList(c *gin.Context) {
	ctx, cancel := requestContext(c)
	defer cancel()
	result, err := h.logic.DetectorList(ctx)
	h.respond(c, "查询传感器清单", result, err)
}

// Detector 处理 GET /webMims/detector?uuid=...。
// @Summary 查询传感器最后数据库快照
// @Tags 传感器
// @Produce json
// @Param uuid query string true "传感器UUID"
// @Success 200 {object} Detector
// @Router /webMims/detector [get]
func (h *Handler) Detector(c *gin.Context) {
	ctx, cancel := requestContext(c)
	defer cancel()
	result, err := h.logic.Detector(ctx, c.Query("uuid"))
	h.respond(c, "查询传感器快照", result, err)
}

// BatteryConfig 处理 GET /webMims/battery?deviceIp=...。
// @Summary 查询电池配置
// @Tags 电池
// @Produce json
// @Param deviceIp query string true "关联摄像机IP"
// @Success 200 {object} BatteryConfig
// @Router /webMims/battery [get]
func (h *Handler) BatteryConfig(c *gin.Context) {
	ctx, cancel := requestContext(c)
	defer cancel()
	result, err := h.logic.BatteryConfig(ctx, c.Query("deviceIp"))
	h.respond(c, "查询电池配置", result, err)
}

// SaveBatteryConfig 处理 POST /webMims/battery，只保存配置且不伪造硬件连接成功。
// @Summary 保存电池配置
// @Tags 电池
// @Accept json
// @Produce json
// @Param body body BatteryConfig true "电池配置"
// @Success 200 {object} map[string]any
// @Router /webMims/battery [post]
func (h *Handler) SaveBatteryConfig(c *gin.Context) {
	var input BatteryConfig
	if err := c.ShouldBindJSON(&input); err != nil {
		h.respond(c, "保存电池配置", nil, ErrInvalidParameter)
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	err := h.logic.SaveBatteryConfig(ctx, input)
	if err == nil {
		h.log.Info("电池配置保存成功", zap.String("operator", operator(c)), zap.String("device_ip", input.DeviceIP))
	}
	h.respond(c, "保存电池配置", gin.H{}, err)
}

// DeleteBatteryConfig 处理 DELETE /webMims/battery?id=...。
// @Summary 删除电池配置
// @Tags 电池
// @Produce json
// @Param id query string true "配置UUID"
// @Success 200 {object} map[string]any
// @Router /webMims/battery [delete]
func (h *Handler) DeleteBatteryConfig(c *gin.Context) {
	var input DeleteBatteryRequest
	if err := c.ShouldBindQuery(&input); err != nil {
		h.respond(c, "删除电池配置", nil, ErrInvalidParameter)
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	err := h.logic.DeleteBatteryConfig(ctx, input.ID)
	if err == nil {
		h.log.Info("电池配置删除成功", zap.String("operator", operator(c)), zap.String("uuid", input.ID))
	}
	h.respond(c, "删除电池配置", gin.H{}, err)
}

// BatteryStatus 校验旧前端的 deviceUuid，并在协议缺失时拒绝返回模拟快照。
// @Summary 查询电池实时状态（待协议）
// @Tags 电池
// @Failure 501 {object} map[string]string
// @Router /webMims/battery/status [get]
func (h *Handler) BatteryStatus(c *gin.Context) {
	ctx, cancel := requestContext(c)
	defer cancel()
	_, err := h.logic.BatteryStatus(ctx, c.Query("deviceUuid"))
	h.respond(c, "查询电池实时状态", nil, err)
}

// BatteryDischarge 明确拒绝在无协议和现场授权规则时执行维护放电。
// @Summary 电池维护放电（待协议和现场授权）
// @Tags 电池
// @Failure 501 {object} map[string]string
// @Router /webMims/battery/fangDian [post]
func (h *Handler) BatteryDischarge(c *gin.Context) {
	var input BatteryDischargeRequest
	if err := c.ShouldBindQuery(&input); err != nil {
		h.respond(c, "拒绝电池维护放电", nil, ErrInvalidParameter)
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	err := h.logic.RejectBatteryDischarge(ctx, input, operator(c))
	h.log.Warn("电池维护放电未下发", zap.String("operator", operator(c)),
		zap.String("device_uuid", input.DeviceUUID), zap.Error(err))
	h.respond(c, "拒绝电池维护放电", nil, err)
}

// respond 将硬件扩展结果转换为稳定状态码。
func (h *Handler) respond(c *gin.Context, action string, value any, err error) {
	switch {
	case err == nil:
		c.JSON(http.StatusOK, value)
	case errors.Is(err, ErrInvalidParameter):
		c.JSON(http.StatusBadRequest, gin.H{"msg": ErrInvalidParameter.Error()})
	case errors.Is(err, ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"msg": ErrNotFound.Error()})
	case errors.Is(err, ErrProtocolMissing):
		c.JSON(http.StatusNotImplemented, gin.H{"msg": ErrProtocolMissing.Error()})
	case errors.Is(err, ErrAuditFailed):
		h.log.Error(action+"失败", zap.String("operator", operator(c)), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"msg": ErrAuditFailed.Error()})
	default:
		h.log.Error(action+"失败", zap.String("operator", operator(c)), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"msg": "硬件扩展数据服务异常"})
	}
}

// requestContext 给每次数据库访问设置统一超时。
func requestContext(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), 5*time.Second)
}

// operator 返回 RBAC 中间件写入的当前用户 ID。
func operator(c *gin.Context) string {
	value, _ := c.Get("user_id")
	result, _ := value.(string)
	return result
}
