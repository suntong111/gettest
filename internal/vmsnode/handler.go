package vmsnode

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Handler 是 GET /webMims/vms 独立的 Gin 控制器。
type Handler struct {
	logic *Logic
	log   *zap.Logger
}

// NewHandler 创建 VMS/IMS 节点查询控制器。
func NewHandler(logic *Logic, log *zap.Logger) *Handler {
	return &Handler{logic: logic, log: log}
}

// List 处理设备管理页面的分析地址列表查询。
// @Summary 查询视频 VMS 或图片 IMS 节点
// @Tags 设备管理
// @Produce json
// @Param analysisType query int true "分析类型；3 为图片分析，其余整数为视频分析"
// @Success 200 {object} ListResult
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/vms [get]
func (h *Handler) List(c *gin.Context) {
	raw := strings.TrimSpace(c.Query("analysisType"))
	analysisType, err := strconv.Atoi(raw)
	if err != nil {
		h.log.Warn("vms node list validation failed", zap.String("operator", currentOperator(c)), zap.String("analysis_type", raw), zap.Error(ErrInvalidAnalysisType))
		c.JSON(http.StatusBadRequest, gin.H{"code": "mimsErrorArgs", "msg": "get analysisType error"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()
	result, err := h.logic.List(ctx, analysisType)
	if err != nil {
		h.log.Error("vms node list query failed", zap.String("operator", currentOperator(c)), zap.Int("analysis_type", analysisType), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": "mimsErrorDB", "msg": "get vms list error"})
		return
	}
	h.log.Info("vms node list query succeeded", zap.String("operator", currentOperator(c)), zap.Int("analysis_type", analysisType), zap.Int("total", result.Total))
	c.JSON(http.StatusOK, result)
}

// currentOperator 返回 RBAC 中间件写入的当前操作者 ID。
func currentOperator(c *gin.Context) string {
	value, _ := c.Get("user_id")
	operator, _ := value.(string)
	return operator
}
