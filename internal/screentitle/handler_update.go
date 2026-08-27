package screentitle

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Update 处理 PUT /webMims/screen/title，保存标题设置页面的一条内容。
// @Summary 修改大屏标题配置
// @Tags 大屏标题
// @Accept json
// @Produce json
// @Param body body UpdateInput true "包含 uuid 的标题配置"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/screen/title [put]
func (h *Handler) Update(c *gin.Context) {
	var input UpdateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		h.log.Warn("screen title update parameters rejected", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"msg": "标题参数错误"})
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	if err := h.logic.UpdateTitle(ctx, input); err != nil {
		h.writeError(c, "screen title update", err)
		return
	}
	h.log.Info("screen title updated", zap.String("operator", operator(c)), zap.String("uuid", input.UUID), zap.String("screen_type", input.ScreenType))
	c.JSON(http.StatusOK, gin.H{"msg": "修改成功"})
}
