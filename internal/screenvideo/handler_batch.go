package screenvideo

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Replace 处理 POST /webMims/screen/videoList，一键替换或清空一个大屏的视频配置。
// @Summary 一键配置或停止大屏视频
// @Tags 大屏视频窗口
// @Accept json
// @Produce json
// @Param body body BatchInput true "整批视频窗口配置"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/screen/videoList [post]
func (h *Handler) Replace(c *gin.Context) {
	var input BatchInput
	if err := c.ShouldBindJSON(&input); err != nil {
		h.log.Warn("screen video batch parameters rejected", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"msg": "大屏视频参数错误"})
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	if err := h.logic.ReplaceVideos(ctx, input); err != nil {
		h.writeError(c, "screen video batch replace", err)
		return
	}
	h.log.Info("screen video batch replaced", zap.String("operator", operator(c)), zap.String("screen_type", input.ScreenType), zap.Int("video_count", len(input.ScreenVideoList)), zap.Bool("stopped", len(input.ScreenVideoList) == 0))
	c.JSON(http.StatusOK, gin.H{"msg": "配置成功"})
}
