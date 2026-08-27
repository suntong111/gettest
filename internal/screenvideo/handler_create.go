package screenvideo

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Create 处理 POST /webMims/screen/video，新增一个视频窗口配置。
// @Summary 新增大屏视频窗口配置
// @Tags 大屏视频窗口
// @Accept json
// @Produce json
// @Param body body CreateInput true "视频窗口配置"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/screen/video [post]
func (h *Handler) Create(c *gin.Context) {
	var input CreateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		h.log.Warn("screen video create parameters rejected", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"msg": "大屏视频参数错误"})
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	uuid, err := h.logic.CreateVideo(ctx, input)
	if err != nil {
		h.writeError(c, "screen video create", err)
		return
	}
	h.log.Info("screen video created", zap.String("operator", operator(c)), zap.String("uuid", uuid), zap.String("device_uuid", input.DeviceUUID), zap.Int("channel_id", input.ChannelID), zap.String("screen_type", input.ScreenType))
	c.JSON(http.StatusOK, gin.H{"uuid": uuid})
}
