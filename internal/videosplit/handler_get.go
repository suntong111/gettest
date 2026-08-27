package videosplit

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Get 处理 GET /webMims/screen/videoSplit，供系统设置和监控播放器读取。
// @Summary 查询全局视频分屏配置
// @Tags 视频分屏配置
// @Success 200 {object} Config
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/screen/videoSplit [get]
func (h *Handler) Get(c *gin.Context) {
	ctx, cancel := requestContext(c)
	defer cancel()
	item, err := h.logic.GetConfig(ctx)
	if err != nil {
		h.writeError(c, "video split get", err)
		return
	}
	h.log.Info("video split get succeeded", zap.String("uuid", item.UUID), zap.Intp("max_video_num", item.MaxVideoNum), zap.Intp("video_split_type", item.VideoSplitType), zap.Intp("poll_interval", item.PollInterval))
	c.JSON(http.StatusOK, item)
}
