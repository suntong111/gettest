package systemset

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
)

// ListDevicePositions 处理 GET /webMims/position/devicePosition。
// @Summary 查询设备位置信息
// @Tags 系统设置
// @Success 200 {object} map[string]interface{}
// @Router /webMims/position/devicePosition [get]
func (h *Handler) ListDevicePositions(c *gin.Context) {
	ctx, cancel := requestContext(c)
	defer cancel()
	v, err := h.logic.ListDevicePositions(ctx)
	if err != nil {
		h.writeError(c, "device position list", err)
		return
	}
	h.log.Info("device positions listed", zap.String("operator", operator(c)), zap.Int("total", len(v)))
	c.JSON(http.StatusOK, gin.H{"total": len(v), "infoList": v})
}

// ListRelations 处理 GET /webMims/position/positionRelation。
// @Summary 查询设备关联信息
// @Tags 系统设置
// @Success 200 {object} map[string]interface{}
// @Router /webMims/position/positionRelation [get]
func (h *Handler) ListRelations(c *gin.Context) {
	ctx, cancel := requestContext(c)
	defer cancel()
	v, err := h.logic.ListRelations(ctx)
	if err != nil {
		h.writeError(c, "position relation list", err)
		return
	}
	h.log.Info("position relations listed", zap.String("operator", operator(c)), zap.Int("total", len(v)))
	c.JSON(http.StatusOK, gin.H{"total": len(v), "infoList": v})
}

// ListPositionAnalysis 处理 GET /webMims/position/positionAnalysis。
// @Summary 查询位置分析信息
// @Tags 系统设置
// @Success 200 {object} map[string]interface{}
// @Router /webMims/position/positionAnalysis [get]
func (h *Handler) ListPositionAnalysis(c *gin.Context) {
	ctx, cancel := requestContext(c)
	defer cancel()
	v, err := h.logic.ListPositionAnalysis(ctx)
	if err != nil {
		h.writeError(c, "position analysis list", err)
		return
	}
	h.log.Info("position analysis listed", zap.String("operator", operator(c)), zap.Int("total", len(v)))
	c.JSON(http.StatusOK, gin.H{"total": len(v), "infoList": v})
}

// ListStandbyIPs 处理 GET /webMims/device/standbyIp。
// @Summary 查询备用 IP 配置
// @Tags 系统设置
// @Success 200 {object} map[string]interface{}
// @Router /webMims/device/standbyIp [get]
func (h *Handler) ListStandbyIPs(c *gin.Context) {
	ctx, cancel := requestContext(c)
	defer cancel()
	v, err := h.logic.ListStandbyIPs(ctx)
	if err != nil {
		h.writeError(c, "standby ip list", err)
		return
	}
	h.log.Info("standby ips listed", zap.String("operator", operator(c)), zap.Int("total", len(v)))
	c.JSON(http.StatusOK, gin.H{"total": len(v), "infoList": v})
}
