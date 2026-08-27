package screentitle

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Delete 处理 DELETE /webMims/screen/title?id={uuid}，精确删除一条配置。
// @Summary 删除大屏标题配置
// @Tags 大屏标题
// @Param id query string true "标题 UUID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/screen/title [delete]
func (h *Handler) Delete(c *gin.Context) {
	uuid := strings.TrimSpace(c.Query("id"))
	ctx, cancel := requestContext(c)
	defer cancel()
	if err := h.logic.DeleteTitle(ctx, uuid); err != nil {
		h.writeError(c, "screen title delete", err)
		return
	}
	h.log.Info("screen title deleted", zap.String("operator", operator(c)), zap.String("uuid", uuid))
	c.JSON(http.StatusOK, gin.H{"msg": "删除成功"})
}
