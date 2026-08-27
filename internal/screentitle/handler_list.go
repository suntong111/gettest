package screentitle

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// List 处理 GET /webMims/screen/title，供标题设置和各个大屏共同读取。
// @Summary 查询大屏标题配置
// @Tags 大屏标题
// @Success 200 {object} map[string]interface{}
// @Failure 403 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/screen/title [get]
func (h *Handler) List(c *gin.Context) {
	ctx, cancel := requestContext(c)
	defer cancel()
	items, err := h.logic.ListTitles(ctx)
	if err != nil {
		h.writeError(c, "screen title list", err)
		return
	}
	h.log.Info("screen title list succeeded", zap.Int("total", len(items)))
	c.JSON(http.StatusOK, gin.H{"total": len(items), "titleList": items})
}
