package device

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Handler 是设备管理页面独立的 Gin 控制器。
type Handler struct {
	logic *Logic
	log   *zap.Logger
}

// NewHandler 创建设备管理控制器。
func NewHandler(logic *Logic, log *zap.Logger) *Handler { return &Handler{logic: logic, log: log} }

// List 处理设备管理页面的分页查询。
// @Summary 分页查询设备
// @Tags 设备管理
// @Produce json
// @Param page query int false "页码"
// @Param pageSize query int false "每页数量"
// @Param keyword query string false "设备名称、设备编号或 IP"
// @Param placeId query string false "区域编号"
// @Param status query string false "online/offline"
// @Param analysisType query int false "分析类型 0-3"
// @Success 200 {object} ListResult
// @Failure 400 {object} map[string]any
// @Failure 403 {object} map[string]any
// @Failure 418 {object} map[string]any
// @Router /webMims/device [get]
func (h *Handler) List(c *gin.Context) {
	filter, err := parseListFilter(c)
	if err != nil {
		h.log.Warn("device list validation failed", zap.String("operator", deviceOperator(c)), zap.Error(err), zap.String("query", c.Request.URL.RawQuery))
		c.JSON(http.StatusBadRequest, gin.H{"code": 40001, "message": err.Error()})
		return
	}
	ctx, cancel := deviceTimeout(c)
	defer cancel()
	result, err := h.logic.List(ctx, filter)
	if err != nil {
		h.log.Error("device list query failed", zap.String("operator", deviceOperator(c)), zap.Error(err), zap.Any("filter", filter))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 50001, "message": "failed to query devices"})
		return
	}
	h.log.Info("device list query succeeded", zap.String("operator", deviceOperator(c)), zap.Int64("total", result.Total), zap.Int("returned", len(result.DeviceInfoList)), zap.Any("filter", filter))
	c.JSON(http.StatusOK, result)
}

// Create 处理新增设备请求；摄像机离线时仍保存，初始状态为 offline。
// @Summary 新增设备
// @Tags 设备管理
// @Accept json
// @Produce json
// @Param body body SaveInput true "设备表单"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/device [post]
func (h *Handler) Create(c *gin.Context) {
	var input SaveInput
	if err := c.ShouldBindJSON(&input); err != nil {
		h.log.Warn("device create bind failed", zap.String("operator", deviceOperator(c)), zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"msg": ErrInvalidInput.Error()})
		return
	}
	ctx, cancel := deviceTimeout(c)
	defer cancel()
	uuid, err := h.logic.Create(ctx, input)
	if err != nil {
		h.writeError(c, "device create failed", err, input.UUID)
		return
	}
	h.log.Info("device created", zap.String("operator", deviceOperator(c)), zap.String("device_uuid", uuid), zap.String("device_name", strings.TrimSpace(input.DeviceName)), zap.String("device_ip", strings.TrimSpace(input.IP)), zap.Int("analysis_type", input.AnalysisType))
	c.JSON(http.StatusOK, gin.H{"result": "success"})
}

// Update 处理设备连接信息修改请求，不接受前端覆盖运行时在线状态。
// @Summary 修改设备
// @Tags 设备管理
// @Accept json
// @Produce json
// @Param body body SaveInput true "设备表单，uuid 必填"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/device [put]
func (h *Handler) Update(c *gin.Context) {
	var input SaveInput
	if err := c.ShouldBindJSON(&input); err != nil {
		h.log.Warn("device update bind failed", zap.String("operator", deviceOperator(c)), zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"msg": ErrInvalidInput.Error()})
		return
	}
	ctx, cancel := deviceTimeout(c)
	defer cancel()
	if err := h.logic.Update(ctx, input); err != nil {
		h.writeError(c, "device update failed", err, input.UUID)
		return
	}
	h.log.Info("device updated", zap.String("operator", deviceOperator(c)), zap.String("device_uuid", strings.TrimSpace(input.UUID)), zap.String("device_name", strings.TrimSpace(input.DeviceName)), zap.String("device_ip", strings.TrimSpace(input.IP)), zap.Int("analysis_type", input.AnalysisType))
	c.JSON(http.StatusOK, gin.H{"result": "success"})
}

// Delete 处理设备删除请求，并保护仍被任务或监控画面引用的数据。
// @Summary 删除设备
// @Tags 设备管理
// @Produce json
// @Param id query string true "设备 uuid"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/device [delete]
func (h *Handler) Delete(c *gin.Context) {
	uuid := strings.TrimSpace(c.Query("id"))
	ctx, cancel := deviceTimeout(c)
	defer cancel()
	if err := h.logic.Delete(ctx, uuid); err != nil {
		h.writeError(c, "device delete failed", err, uuid)
		return
	}
	h.log.Info("device deleted", zap.String("operator", deviceOperator(c)), zap.String("device_uuid", uuid))
	c.JSON(http.StatusOK, gin.H{"result": "success"})
}

// writeError 将设备业务错误转换为前端可识别的 HTTP 响应并写入 zap 日志。
func (h *Handler) writeError(c *gin.Context, action string, err error, uuid string) {
	status, message := http.StatusInternalServerError, "设备服务异常"
	switch {
	case errors.Is(err, ErrInvalidInput), errors.Is(err, ErrPlaceMissing):
		status, message = http.StatusBadRequest, err.Error()
	case errors.Is(err, ErrNotFound):
		status, message = http.StatusNotFound, err.Error()
	case errors.Is(err, ErrJobInUse), errors.Is(err, ErrInUse):
		status, message = http.StatusConflict, err.Error()
	}
	fields := []zap.Field{zap.String("operator", deviceOperator(c)), zap.String("device_uuid", strings.TrimSpace(uuid)), zap.Error(err)}
	if status >= http.StatusInternalServerError {
		h.log.Error(action, fields...)
	} else {
		h.log.Warn(action, fields...)
	}
	c.JSON(status, gin.H{"msg": message})
}

// parseListFilter 解析并校验设备列表查询参数。
func parseListFilter(c *gin.Context) (ListFilter, error) {
	page, err := positiveInt(c.DefaultQuery("page", "1"), "page", 1, 1_000_000)
	if err != nil {
		return ListFilter{}, err
	}
	pageSize, err := positiveInt(c.DefaultQuery("pageSize", "20"), "pageSize", 1, 100)
	if err != nil {
		return ListFilter{}, err
	}
	filter := ListFilter{Page: page, PageSize: pageSize, Keyword: strings.TrimSpace(c.Query("keyword")), PlaceID: strings.TrimSpace(c.Query("placeId")), Status: strings.TrimSpace(c.Query("status"))}
	if raw := c.Query("analysisType"); raw != "" {
		value, err := positiveInt(raw, "analysisType", 0, 3)
		if err != nil {
			return ListFilter{}, err
		}
		filter.AnalysisType = &value
	}
	return filter, nil
}

// positiveInt 校验指定整数是否位于允许范围。
func positiveInt(raw, name string, min, max int) (int, error) {
	value, err := strconv.Atoi(raw)
	if err != nil || value < min || value > max {
		return 0, &validationError{field: name, min: min, max: max}
	}
	return value, nil
}

// validationError 表示设备列表查询参数超出允许范围。
type validationError struct {
	field    string
	min, max int
}

// Error 返回设备列表参数错误说明。
func (e *validationError) Error() string {
	return e.field + " must be between " + strconv.Itoa(e.min) + " and " + strconv.Itoa(e.max)
}

// deviceTimeout 为设备数据库操作设置统一的超时时间。
func deviceTimeout(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), 5*time.Second)
}

// deviceOperator 返回 RBAC 中间件写入的当前操作者 ID。
func deviceOperator(c *gin.Context) string {
	value, _ := c.Get("user_id")
	operator, _ := value.(string)
	return operator
}
