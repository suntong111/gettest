package videosplit

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Save 处理 POST /webMims/screen/videoSplit，保存系统设置页面的两个字段。
// @Summary 保存全局视频分屏配置
// @Tags 视频分屏配置
// @Accept json
// @Produce json
// @Param body body SaveInput true "最大视频数量和轮询秒数"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/screen/videoSplit [post]
func (h *Handler) Save(c *gin.Context) {
	var input SaveInput
	if err := c.ShouldBindJSON(&input); err != nil {
		h.log.Warn("video split save parameters rejected", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"msg": "视频分屏参数错误"})
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	if err := h.logic.SaveConfig(ctx, input); err != nil {
		h.writeError(c, "video split save", err)
		return
	}
	h.log.Info("video split saved", zap.String("operator", operator(c)), zap.Int("max_video_num", input.MaxVideoNum), zap.Int("poll_interval", input.PollInterval))
	c.JSON(http.StatusOK, gin.H{"msg": "保存成功"})
}
