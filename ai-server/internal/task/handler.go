package task

import (
	"context"
	"crypto/subtle"
	"errors"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
	"strings"
	"time"
)

// Handler 是WebMims以后调用的独立AI编排接口控制器。
type Handler struct {
	service *Service
	token   string
	log     *zap.Logger
}

// NewHandler 创建AI编排控制器。
func NewHandler(service *Service, token string, log *zap.Logger) *Handler {
	return &Handler{service: service, token: token, log: log}
}

// Start 处理POST /internal/ai/tasks，启动服务器或开发板分析任务。
func (h *Handler) Start(c *gin.Context) {
	var input StartRequest
	if c.ShouldBindJSON(&input) != nil {
		h.writeError(c, ErrInvalidParameter)
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	result, err := h.service.Start(ctx, input)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

// Get 处理GET /internal/ai/tasks/:jobId，查询本进程已成功编排的任务。
func (h *Handler) Get(c *gin.Context) {
	result, err := h.service.Get(c.Param("jobId"))
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

// Stop 处理DELETE /internal/ai/tasks/:jobId，只停止指定任务。
func (h *Handler) Stop(c *gin.Context) {
	var input StopRequest
	if c.ShouldBindJSON(&input) != nil {
		h.writeError(c, ErrInvalidParameter)
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	if err := h.service.Stop(ctx, c.Param("jobId"), input.DeviceUUID); err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, AcceptedResponse{Accepted: true})
}

// RequireToken 校验WebMims与ai-server之间的服务令牌，不使用浏览器登录JWT。
func (h *Handler) RequireToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		provided := strings.TrimSpace(c.GetHeader("X-AI-Token"))
		if h.token == "" || subtle.ConstantTimeCompare([]byte(provided), []byte(h.token)) != 1 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, ErrorResponse{Code: "AI_UNAUTHORIZED", Msg: "AI编排接口认证失败"})
			return
		}
		c.Next()
	}
}

func (h *Handler) writeError(c *gin.Context, err error) {
	status, code := http.StatusInternalServerError, "AI_INTERNAL_ERROR"
	switch {
	case errors.Is(err, ErrInvalidParameter):
		status, code = http.StatusBadRequest, "AI_INVALID_PARAMETER"
	case errors.Is(err, ErrTaskNotFound):
		status, code = http.StatusNotFound, "AI_TASK_NOT_FOUND"
	case errors.Is(err, ErrTaskDisabled):
		status, code = http.StatusConflict, "AI_TASK_DISABLED"
	case errors.Is(err, ErrUnsupportedAnalysis):
		status, code = http.StatusUnprocessableEntity, "AI_ANALYSIS_TYPE_UNSUPPORTED"
	case errors.Is(err, ErrBindingMismatch):
		status, code = http.StatusConflict, "AI_BINDING_MISMATCH"
	case errors.Is(err, ErrMediaUnavailable):
		status, code = http.StatusBadGateway, "AI_MEDIA_UNAVAILABLE"
	case errors.Is(err, ErrProviderPending):
		status, code = http.StatusNotImplemented, "AI_PROVIDER_CONTRACT_PENDING"
	}
	h.log.Warn("AI编排请求失败", zap.String("code", code), zap.Error(err))
	c.JSON(status, ErrorResponse{Code: code, Msg: err.Error()})
}

func requestContext(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), 20*time.Second)
}
