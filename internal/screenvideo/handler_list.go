package screenvideo

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// List 处理 GET /webMims/screen/video，按大屏类型返回分页窗口配置。
// @Summary 查询大屏视频窗口配置
// @Tags 大屏视频窗口
// @Produce json
// @Param page query int false "页码"
// @Param pageSize query int false "每页数量"
// @Param screenType query string false "大屏类型；两屏为空，五屏为 screen6"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/screen/video [get]
func (h *Handler) List(c *gin.Context) {
	var filter ListFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		h.log.Warn("screen video list parameters rejected", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"msg": "大屏视频参数错误"})
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	total, items, err := h.logic.ListVideos(ctx, filter)
	if err != nil {
		h.writeError(c, "screen video list", err)
		return
	}
	h.log.Info("screen video listed", zap.String("operator", operator(c)), zap.String("screen_type", filter.ScreenType), zap.Int("total", total), zap.Int("returned", len(items)))
	c.JSON(http.StatusOK, gin.H{"total": total, "screenVideoList": items})
}
