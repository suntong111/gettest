package homepage

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Handler 是组态首页七个只读接口的 Gin 控制器。
type Handler struct {
	logic *Logic
	log   *zap.Logger
}

// NewHandler 创建首页数据控制器。
func NewHandler(logic *Logic, log *zap.Logger) *Handler { return &Handler{logic: logic, log: log} }

// TodayDataByJobType 处理 GET /webMims/taskData/todayDataByJobType。
// @Summary 查询当天报警类型统计
// @Tags 首页数据
// @Produce json
// @Success 200 {object} TodayAlarmResult
// @Router /webMims/taskData/todayDataByJobType [get]
func (h *Handler) TodayDataByJobType(c *gin.Context) {
	ctx, cancel := homepageContext(c)
	defer cancel()
	result, err := h.logic.TodayDataByJobType(ctx)
	h.respond(c, "查询当天报警类型统计", result, err)
}

// Last7DaysCount 处理 GET /webMims/taskData/last7DaysCount。
// @Summary 查询最近七天报警统计
// @Tags 首页数据
// @Produce json
// @Success 200 {object} LastDaysResult
// @Router /webMims/taskData/last7DaysCount [get]
func (h *Handler) Last7DaysCount(c *gin.Context) {
	ctx, cancel := homepageContext(c)
	defer cancel()
	result, err := h.logic.Last7DaysCount(ctx)
	h.respond(c, "查询最近七天报警统计", result, err)
}

// DeviceClasses 处理 GET /webMims/deviceClass。
// @Summary 查询数据库已有设备类型
// @Tags 首页数据
// @Produce json
// @Success 200 {object} DeviceClassResult
// @Router /webMims/deviceClass [get]
func (h *Handler) DeviceClasses(c *gin.Context) {
	ctx, cancel := homepageContext(c)
	defer cancel()
	result, err := h.logic.DeviceClasses(ctx)
	h.respond(c, "查询设备类型", result, err)
}

// DeviceCount 处理 GET /webMims/device/count。
// @Summary 查询设备在线统计
// @Tags 首页数据
// @Produce json
// @Param codeList query string false "逗号分隔的 deviceType"
// @Success 200 {object} DeviceCountResult
// @Failure 400 {object} map[string]string
// @Router /webMims/device/count [get]
func (h *Handler) DeviceCount(c *gin.Context) {
	ctx, cancel := homepageContext(c)
	defer cancel()
	result, err := h.logic.DeviceCount(ctx, c.Query("codeList"))
	h.respond(c, "查询设备在线统计", result, err)
}

// PlaceDeviceCount 处理 GET /webMims/device/placeDevCount。
// @Summary 查询区域设备统计
// @Tags 首页数据
// @Produce json
// @Success 200 {object} PlaceDeviceResult
// @Router /webMims/device/placeDevCount [get]
func (h *Handler) PlaceDeviceCount(c *gin.Context) {
	ctx, cancel := homepageContext(c)
	defer cancel()
	result, err := h.logic.PlaceDeviceCount(ctx)
	h.respond(c, "查询区域设备统计", result, err)
}

// LastAlarmVideo 处理 GET /webMims/screen/lastAlarmVideo。
// @Summary 查询最后报警视频设备
// @Tags 首页数据
// @Produce json
// @Success 200 {object} AlarmVideo
// @Router /webMims/screen/lastAlarmVideo [get]
func (h *Handler) LastAlarmVideo(c *gin.Context) {
	ctx, cancel := homepageContext(c)
	defer cancel()
	result, err := h.logic.LastAlarmVideo(ctx)
	h.respond(c, "查询最后报警视频", result, err)
}

// MachineStatusRecords 处理 GET /webMims/position/machineStatusRecord。
// @Summary 查询采煤机启停记录
// @Tags 首页数据
// @Produce json
// @Param page query int false "页码，默认 1"
// @Param pageSize query int false "每页数量，默认 10，最大 100"
// @Success 200 {object} MachineStatusResult
// @Failure 400 {object} map[string]string
// @Router /webMims/position/machineStatusRecord [get]
func (h *Handler) MachineStatusRecords(c *gin.Context) {
	page, pageSize, err := homepagePage(c)
	if err != nil {
		h.respond(c, "查询采煤机启停记录", MachineStatusResult{}, err)
		return
	}
	ctx, cancel := homepageContext(c)
	defer cancel()
	result, err := h.logic.MachineStatusRecords(ctx, page, pageSize)
	h.respond(c, "查询采煤机启停记录", result, err)
}

// respond 把首页查询结果或稳定错误格式写回前端。
func (h *Handler) respond(c *gin.Context, action string, value any, err error) {
	if err == nil {
		c.JSON(http.StatusOK, value)
		return
	}
	if errors.Is(err, ErrInvalidParameter) {
		c.JSON(http.StatusBadRequest, gin.H{"msg": ErrInvalidParameter.Error()})
		return
	}
	h.log.Error(action+"失败", zap.String("operator", homepageOperator(c)), zap.Error(err))
	c.JSON(http.StatusInternalServerError, gin.H{"msg": "首页数据服务异常"})
}

// homepageContext 为每次首页数据库查询设置统一超时。
func homepageContext(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), 5*time.Second)
}

// homepagePage 解析并校验机器状态分页参数。
func homepagePage(c *gin.Context) (int, int, error) {
	page, pageSize := 1, 10
	var err error
	if raw := c.Query("page"); raw != "" {
		page, err = strconv.Atoi(raw)
		if err != nil {
			return 0, 0, ErrInvalidParameter
		}
	}
	if raw := c.Query("pageSize"); raw != "" {
		pageSize, err = strconv.Atoi(raw)
		if err != nil {
			return 0, 0, ErrInvalidParameter
		}
	}
	if page < 1 || pageSize < 1 || pageSize > 100 {
		return 0, 0, ErrInvalidParameter
	}
	return page, pageSize, nil
}

// homepageOperator 返回 RBAC 中间件写入的当前用户 ID。
func homepageOperator(c *gin.Context) string {
	value, _ := c.Get("user_id")
	operator, _ := value.(string)
	return operator
}
