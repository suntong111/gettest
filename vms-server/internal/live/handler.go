package live

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Handler 提供原VMS Live接口以及有二进制证据的Analysis兼容接口。
type Handler struct {
	service *Service
	log     *zap.Logger
}

// NewHandler 创建VMS HTTP控制器。
func NewHandler(service *Service, log *zap.Logger) *Handler {
	return &Handler{service: service, log: log}
}

// OpenLive 处理POST /vms/live并仅在codec成功启动后返回播放地址。
func (h *Handler) OpenLive(c *gin.Context) {
	started := time.Now()
	var request LiveRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		h.writeError(c, ErrInvalidParameter)
		return
	}
	response, err := h.service.OpenLive(c.Request.Context(), request)
	h.logResult("vms live open", request, "", started, err)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, response)
}

// OpenVideo 处理当前原程序POST /vms/video，并严格校验设备直连字段。
func (h *Handler) OpenVideo(c *gin.Context) {
	started := time.Now()
	var request LiveRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		h.writeError(c, ErrInvalidParameter)
		return
	}
	response, err := h.service.OpenVideo(c.Request.Context(), request)
	h.logResult("vms video open", request, "", started, err)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, response)
}

// CloseLive 处理DELETE /vms/live并停止对应codec进程。
func (h *Handler) CloseLive(c *gin.Context) {
	started := time.Now()
	request, err := bindDeleteRequest(c)
	if err == nil {
		err = h.service.CloseLive(request)
	}
	h.logResult("vms live close", request, "", started, err)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{})
}

// CloseVideo 处理当前原程序DELETE /vms/video并停止指定直连视频任务。
func (h *Handler) CloseVideo(c *gin.Context) {
	started := time.Now()
	var request LiveRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		h.writeError(c, ErrInvalidParameter)
		return
	}
	if err := request.NormalizeVideo(); err != nil {
		h.writeError(c, err)
		return
	}
	err := h.service.CloseVideo(request)
	h.logResult("vms video close", request, "", started, err)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{})
}

// OpenAnalysis 处理POST /vms/analysis并启动带-aimodel参数的codec。
func (h *Handler) OpenAnalysis(c *gin.Context) {
	started := time.Now()
	var request AnalysisRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		h.writeError(c, ErrInvalidParameter)
		return
	}
	response, err := h.service.OpenAnalysis(c.Request.Context(), request)
	h.logResult("vms analysis open", request.LiveRequest, request.Analysis, started, err)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, response)
}

// CloseAnalysis 处理DELETE /vms/analysis并停止对应AI任务。
func (h *Handler) CloseAnalysis(c *gin.Context) {
	started := time.Now()
	request, err := bindDeleteRequest(c)
	analysis := strings.TrimSpace(c.Query("analysis"))
	analysisRequest := AnalysisRequest{LiveRequest: request, Analysis: analysis}
	if err == nil {
		err = h.service.CloseAnalysis(analysisRequest)
	}
	h.logResult("vms analysis close", request, analysis, started, err)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{})
}

// Status 返回运行任务摘要，用于运维检查且不暴露摄像机源地址。
func (h *Handler) Status(c *gin.Context) {
	items := h.service.ListSessions()
	c.JSON(http.StatusOK, gin.H{"total": len(items), "list": items})
}

// bindDeleteRequest 同时兼容原Swagger的subtype整数和新版subType字符串。
func bindDeleteRequest(c *gin.Context) (LiveRequest, error) {
	channelID, err := strconv.Atoi(defaultString(c.Query("channelId"), "1"))
	if err != nil {
		return LiveRequest{}, ErrInvalidParameter
	}
	request := LiveRequest{DeviceID: Identifier(c.Query("deviceId")), UUID: c.Query("uuid"), ChannelID: channelID, SubType: c.Query("subType"), PushModel: c.Query("pushModel")}
	if request.SubType == "" && c.Query("subtype") != "" {
		legacy, parseErr := strconv.Atoi(c.Query("subtype"))
		if parseErr != nil {
			return LiveRequest{}, ErrInvalidParameter
		}
		request.LegacySubType = &legacy
	}
	return request, request.Normalize()
}

// logResult 写入不含源URL、用户名和密码的结构化日志。
func (h *Handler) logResult(message string, request LiveRequest, analysis string, started time.Time, err error) {
	fields := []zap.Field{zap.String("device_id", string(request.DeviceID)), zap.String("device_uuid", request.UUID), zap.String("manufacturer", request.Manufacturer), zap.String("device_type", request.DeviceType), zap.Int("channel_id", request.ChannelID), zap.String("sub_type", request.SubType), zap.String("push_model", request.PushModel), zap.Bool("analysis", strings.TrimSpace(analysis) != ""), zap.Duration("duration", time.Since(started))}
	if err != nil {
		h.log.Error(message+" failed", append(fields, zap.Error(err))...)
		return
	}
	h.log.Info(message+" succeeded", fields...)
}

// writeError 将业务错误映射为稳定HTTP状态和JSON消息。
func (h *Handler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrInvalidParameter):
		c.JSON(http.StatusBadRequest, ErrorResponse{Code: "vmsErrorArgs", Msg: "请求参数不合法"})
	case errors.Is(err, ErrSourceNotFound):
		c.JSON(http.StatusNotFound, ErrorResponse{Code: "vmsSourceNotFound", Msg: "未配置设备视频源"})
	case errors.Is(err, ErrAnalysisNotFound):
		c.JSON(http.StatusNotFound, ErrorResponse{Code: "vmsAnalysisNotFound", Msg: "未配置分析模型"})
	case errors.Is(err, ErrSessionNotFound):
		c.JSON(http.StatusNotFound, ErrorResponse{Code: "vmsSessionNotFound", Msg: "视频任务不存在"})
	case errors.Is(err, ErrSessionConflict):
		c.JSON(http.StatusConflict, ErrorResponse{Code: "vmsSessionConflict", Msg: "视频任务冲突"})
	case errors.Is(err, ErrCodecUnavailable):
		c.JSON(http.StatusServiceUnavailable, ErrorResponse{Code: "vmsCodecUnavailable", Msg: "codec执行器不可用"})
	case errors.Is(err, ErrCodecStart):
		c.JSON(http.StatusBadGateway, ErrorResponse{Code: "vmsCodecStartFailed", Msg: "codec启动失败"})
	case errors.Is(err, ErrPublisherTimeout):
		c.JSON(http.StatusBadGateway, ErrorResponse{Code: "vmsPublisherTimeout", Msg: "媒体流发布超时"})
	default:
		c.JSON(http.StatusInternalServerError, ErrorResponse{Code: "vmsInternalError", Msg: "VMS内部错误"})
	}
}

// defaultString 为空查询参数提供兼容默认值。
func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}
