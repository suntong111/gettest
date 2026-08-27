package screenvideo

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Update 处理 PUT /webMims/screen/video，更新指定视频窗口配置。
// @Summary 修改大屏视频窗口配置
// @Tags 大屏视频窗口
// @Accept json
// @Produce json
// @Param body body UpdateInput true "视频窗口配置"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/screen/video [put]
func (h *Handler) Update(c *gin.Context) {
	var input UpdateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		h.log.Warn("screen video update parameters rejected", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"msg": "大屏视频参数错误"})
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	uuid, err := h.logic.UpdateVideo(ctx, input)
	if err != nil {
		h.writeError(c, "screen video update", err)
		return
	}
	h.log.Info("screen video updated", zap.String("operator", operator(c)), zap.String("uuid", uuid), zap.String("device_uuid", input.DeviceUUID), zap.Int("channel_id", input.ChannelID), zap.String("screen_type", input.ScreenType))
	c.JSON(http.StatusOK, gin.H{"uuid": uuid})
}
