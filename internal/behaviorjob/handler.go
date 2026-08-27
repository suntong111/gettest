package behaviorjob

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Handler 是分析规则和摄像机抓图的 Gin 控制器。
type Handler struct {
	logic *Logic
	log   *zap.Logger
}

// NewHandler 创建分析规则控制器。
func NewHandler(logic *Logic, log *zap.Logger) *Handler { return &Handler{logic: logic, log: log} }

// List 处理 GET /webMims/behaviorJob。
// @Summary 查询行为分析规则
// @Tags 行为分析规则
// @Produce json
// @Param id query string false "规则 UUID"
// @Success 200 {object} ListResult
// @Failure 403 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/behaviorJob [get]
func (h *Handler) List(c *gin.Context) {
	ctx, cancel := behaviorTimeout(c)
	defer cancel()
	result, err := h.logic.List(ctx, c.Query("id"))
	if err != nil {
		h.writeError(c, "查询行为规则失败", err, c.Query("id"))
		return
	}
	c.JSON(http.StatusOK, result)
}

// Create 处理 POST /webMims/behaviorJob。
// @Summary 新增行为分析规则
// @Tags 行为分析规则
// @Accept json
// @Produce json
// @Param body body Job true "规则表单"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Router /webMims/behaviorJob [post]
func (h *Handler) Create(c *gin.Context) {
	var input Job
	if err := c.ShouldBindJSON(&input); err != nil {
		h.writeError(c, "新增行为规则参数绑定失败", ErrInvalidInput, "")
		return
	}
	ctx, cancel := behaviorTimeout(c)
	defer cancel()
	uuid, err := h.logic.Create(ctx, input)
	if err != nil {
		h.writeError(c, "新增行为规则失败", err, "")
		return
	}
	h.log.Info("行为规则新增成功", zap.String("operator", behaviorOperator(c)), zap.String("job_uuid", uuid), zap.String("device_uuid", strings.TrimSpace(input.DeviceUUID)), zap.String("job_type", strings.TrimSpace(input.JobType)))
	c.JSON(http.StatusOK, gin.H{"result": "success"})
}

// Update 处理 PUT /webMims/behaviorJob。
// @Summary 修改行为分析规则
// @Tags 行为分析规则
// @Accept json
// @Produce json
// @Param body body Job true "规则表单，uuid 必填"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Router /webMims/behaviorJob [put]
func (h *Handler) Update(c *gin.Context) {
	var input Job
	if err := c.ShouldBindJSON(&input); err != nil {
		h.writeError(c, "修改行为规则参数绑定失败", ErrInvalidInput, "")
		return
	}
	ctx, cancel := behaviorTimeout(c)
	defer cancel()
	if err := h.logic.Update(ctx, input); err != nil {
		h.writeError(c, "修改行为规则失败", err, input.UUID)
		return
	}
	h.log.Info("行为规则修改成功", zap.String("operator", behaviorOperator(c)), zap.String("job_uuid", strings.TrimSpace(input.UUID)), zap.String("device_uuid", strings.TrimSpace(input.DeviceUUID)), zap.String("job_type", strings.TrimSpace(input.JobType)))
	c.JSON(http.StatusOK, gin.H{"result": "success"})
}

// Delete 处理 DELETE /webMims/behaviorJob?id={uuid}。
// @Summary 删除行为分析规则
// @Tags 行为分析规则
// @Produce json
// @Param id query string true "规则 UUID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /webMims/behaviorJob [delete]
func (h *Handler) Delete(c *gin.Context) {
	uuid := strings.TrimSpace(c.Query("id"))
	ctx, cancel := behaviorTimeout(c)
	defer cancel()
	if err := h.logic.Delete(ctx, uuid); err != nil {
		h.writeError(c, "删除行为规则失败", err, uuid)
		return
	}
	h.log.Info("行为规则删除成功", zap.String("operator", behaviorOperator(c)), zap.String("job_uuid", uuid))
	c.JSON(http.StatusOK, gin.H{"result": "success"})
}

// ListByDevice 处理 GET /webMims/behaviorJobDevice?id={deviceUuid}。
// @Summary 按设备查询规则框
// @Tags 行为分析规则
// @Produce json
// @Param id query string true "设备 UUID"
// @Success 200 {object} ListResult
// @Failure 400 {object} map[string]string
// @Router /webMims/behaviorJobDevice [get]
func (h *Handler) ListByDevice(c *gin.Context) {
	deviceUUID := strings.TrimSpace(c.Query("id"))
	ctx, cancel := behaviorTimeout(c)
	defer cancel()
	result, err := h.logic.ListByDevice(ctx, deviceUUID)
	if err != nil {
		h.writeError(c, "按设备查询行为规则失败", err, deviceUUID)
		return
	}
	c.JSON(http.StatusOK, result)
}

// CapturePhoto 处理 POST /webMims/photo，返回本次真实抓图的可访问 URL。
// @Summary 获取摄像机抓拍图
// @Tags 行为分析规则
// @Accept json
// @Produce json
// @Param body body PhotoRequest true "设备 UUID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 502 {object} map[string]string
// @Router /webMims/photo [post]
func (h *Handler) CapturePhoto(c *gin.Context) {
	var input PhotoRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		h.writeError(c, "摄像机抓图参数绑定失败", ErrInvalidInput, "")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()
	url, err := h.logic.CapturePhoto(ctx, input.UUID)
	if err != nil {
		h.writeError(c, "摄像机抓图失败", err, input.UUID)
		return
	}
	h.log.Info("摄像机抓图成功", zap.String("operator", behaviorOperator(c)), zap.String("device_uuid", strings.TrimSpace(input.UUID)), zap.String("photo_url", url))
	c.JSON(http.StatusOK, gin.H{"url": url})
}

// GetPhoto 处理抓图 URL 的浏览器读取；文件名是不可预测随机值且不暴露设备凭据。
// @Summary 读取摄像机抓拍图
// @Tags 行为分析规则
// @Produce image/jpeg,image/png
// @Param name path string true "随机图片文件名"
// @Success 200 {file} binary
// @Failure 404 {object} map[string]string
// @Router /webMims/photos/cap/{name} [get]
func (h *Handler) GetPhoto(c *gin.Context) {
	body, contentType, err := h.logic.OpenPhoto(c.Param("name"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"msg": "抓图不存在"})
		return
	}
	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusOK, contentType, body)
}

// writeError 把规则业务错误转换为稳定 HTTP 状态并记录脱敏日志。
func (h *Handler) writeError(c *gin.Context, action string, err error, identifier string) {
	status, message := http.StatusInternalServerError, "行为规则服务异常"
	switch {
	case errors.Is(err, ErrInvalidInput):
		status, message = http.StatusBadRequest, ErrInvalidInput.Error()
	case errors.Is(err, ErrNotFound), errors.Is(err, ErrDeviceNotFound):
		status, message = http.StatusNotFound, err.Error()
	case errors.Is(err, ErrDeviceHasJob):
		status, message = http.StatusConflict, err.Error()
	case errors.Is(err, ErrPhotoFailed):
		status, message = http.StatusBadGateway, ErrPhotoFailed.Error()
	}
	fields := []zap.Field{zap.String("operator", behaviorOperator(c)), zap.String("identifier", strings.TrimSpace(identifier)), zap.Error(err)}
	if status >= http.StatusInternalServerError {
		h.log.Error(action, fields...)
	} else {
		h.log.Warn(action, fields...)
	}
	c.JSON(status, gin.H{"msg": message})
}

// behaviorTimeout 为规则数据库操作设置统一超时。
func behaviorTimeout(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), 5*time.Second)
}

// behaviorOperator 返回 RBAC 中间件写入的操作者 ID。
func behaviorOperator(c *gin.Context) string {
	value, _ := c.Get("user_id")
	operator, _ := value.(string)
	return operator
}
