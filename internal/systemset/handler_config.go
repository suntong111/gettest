package systemset

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
)

// GetHeadTail 处理 GET /webMims/screen/headTailVideo。
// @Summary 查询机头机尾相机配置
// @Tags 系统设置
// @Success 200 {object} HeadTailConfig
// @Router /webMims/screen/headTailVideo [get]
func (h *Handler) GetHeadTail(c *gin.Context) {
	ctx, cancel := requestContext(c)
	defer cancel()
	v, err := h.logic.GetHeadTail(ctx)
	if err != nil {
		h.writeError(c, "head tail get", err)
		return
	}
	h.log.Info("head tail config listed", zap.String("operator", operator(c)), zap.String("uuid", v.UUID))
	c.JSON(http.StatusOK, v)
}

// SaveHeadTail 处理 POST /webMims/screen/headTailVideo。
// @Summary 保存机头机尾相机配置
// @Tags 系统设置
// @Accept json
// @Param body body HeadTailConfig true "机头机尾配置"
// @Success 200 {object} map[string]string
// @Router /webMims/screen/headTailVideo [post]
func (h *Handler) SaveHeadTail(c *gin.Context) {
	var v HeadTailConfig
	if err := c.ShouldBindJSON(&v); err != nil {
		h.writeError(c, "head tail bind", ErrInvalidParameter)
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	uuid, err := h.logic.SaveHeadTail(ctx, v)
	if err != nil {
		h.writeError(c, "head tail save", err)
		return
	}
	h.log.Info("head tail config saved", zap.String("operator", operator(c)), zap.String("uuid", uuid), zap.String("head_device_uuid", v.HeadDeviceUUID), zap.String("tail_device_uuid", v.TailDeviceUUID))
	c.JSON(http.StatusOK, gin.H{"uuid": uuid})
}

// GetPositionSwitch 处理 GET /webMims/position/autoPositionSwitch。
// @Summary 查询相机定位开关
// @Tags 系统设置
// @Success 200 {object} PositionSwitchConfig
// @Router /webMims/position/autoPositionSwitch [get]
func (h *Handler) GetPositionSwitch(c *gin.Context) {
	ctx, cancel := requestContext(c)
	defer cancel()
	v, err := h.logic.GetPositionSwitch(ctx)
	if err != nil {
		h.writeError(c, "position switch get", err)
		return
	}
	h.log.Info("position switch listed", zap.String("operator", operator(c)), zap.String("uuid", v.UUID))
	c.JSON(http.StatusOK, v)
}

// SavePositionSwitch 处理 POST /webMims/position/autoPositionSwitch。
// @Summary 保存相机定位开关
// @Tags 系统设置
// @Accept json
// @Param body body PositionSwitchConfig true "定位开关配置"
// @Success 200 {object} map[string]string
// @Router /webMims/position/autoPositionSwitch [post]
func (h *Handler) SavePositionSwitch(c *gin.Context) {
	var v PositionSwitchConfig
	if err := c.ShouldBindJSON(&v); err != nil {
		h.writeError(c, "position switch bind", ErrInvalidParameter)
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	if err := h.logic.SavePositionSwitch(ctx, v); err != nil {
		h.writeError(c, "position switch save", err)
		return
	}
	h.log.Info("position switch saved", zap.String("operator", operator(c)), zap.Int("listen_port", v.PositionListenPort))
	c.JSON(http.StatusOK, gin.H{"msg": "保存成功"})
}

// GetCompany 处理 GET /webMims/screen/companyInfo。
// @Summary 查询企业信息
// @Tags 系统设置
// @Success 200 {object} CompanyInfo
// @Router /webMims/screen/companyInfo [get]
func (h *Handler) GetCompany(c *gin.Context) {
	ctx, cancel := requestContext(c)
	defer cancel()
	v, err := h.logic.GetCompany(ctx)
	if err != nil {
		h.writeError(c, "company get", err)
		return
	}
	h.log.Info("company info listed", zap.String("operator", operator(c)), zap.String("uuid", v.UUID))
	c.JSON(http.StatusOK, v)
}

// SaveCompany 处理 POST /webMims/screen/companyInfo。
// @Summary 保存企业信息
// @Tags 系统设置
// @Accept json
// @Param body body CompanyInfo true "企业信息"
// @Success 200 {object} map[string]string
// @Router /webMims/screen/companyInfo [post]
func (h *Handler) SaveCompany(c *gin.Context) {
	var v CompanyInfo
	if err := c.ShouldBindJSON(&v); err != nil {
		h.writeError(c, "company bind", ErrInvalidParameter)
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	if err := h.logic.SaveCompany(ctx, v); err != nil {
		h.writeError(c, "company save", err)
		return
	}
	h.log.Info("company info saved", zap.String("operator", operator(c)), zap.String("name", v.Name))
	c.JSON(http.StatusOK, gin.H{"msg": "保存成功"})
}
