package screenvideo

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Delete 处理 DELETE /webMims/screen/video?id={uuid}，删除单个窗口配置。
// @Summary 删除大屏视频窗口配置
// @Tags 大屏视频窗口
// @Produce json
// @Param id query string true "窗口配置 UUID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/screen/video [delete]
func (h *Handler) Delete(c *gin.Context) {
	uuid := c.Query("id")
	ctx, cancel := requestContext(c)
	defer cancel()
	if err := h.logic.DeleteVideo(ctx, uuid); err != nil {
		h.writeError(c, "screen video delete", err)
		return
	}
	h.log.Info("screen video deleted", zap.String("operator", operator(c)), zap.String("uuid", uuid))
	c.JSON(http.StatusOK, gin.H{"msg": "删除成功"})
}
