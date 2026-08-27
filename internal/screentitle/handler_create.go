package screentitle

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Create 处理 POST /webMims/screen/title，新增一个唯一标题类型。
// @Summary 新增大屏标题配置
// @Tags 大屏标题
// @Accept json
// @Produce json
// @Param body body CreateInput true "标题配置"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/screen/title [post]
func (h *Handler) Create(c *gin.Context) {
	var input CreateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		h.log.Warn("screen title create parameters rejected", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"msg": "标题参数错误"})
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	if err := h.logic.CreateTitle(ctx, input); err != nil {
		h.writeError(c, "screen title create", err)
		return
	}
	h.log.Info("screen title created", zap.String("operator", operator(c)), zap.String("screen_type", input.ScreenType))
	c.JSON(http.StatusOK, gin.H{"msg": "新增成功"})
}
