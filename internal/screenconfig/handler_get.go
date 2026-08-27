package screenconfig

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Get 处理 GET /webMims/screenConfigFile，返回前端直接渲染的原始组态 JSON。
// @Summary 获取指定区域的组态页面文件
// @Tags 组态页面文件
// @Produce json
// @Param fileName query string true "区域 placeId"
// @Success 200 {object} PageDocument
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/screenConfigFile [get]
func (h *Handler) Get(c *gin.Context) {
	var query FileQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		h.log.Warn("screen config get parameters rejected", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"msg": "组态文件参数错误"})
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	data, place, err := h.logic.Get(ctx, query.FileName)
	if err != nil {
		h.log.Warn("screen config get failed", zap.String("place_id", query.FileName), zap.Error(err))
		h.writeError(c, "screen config get", err)
		return
	}
	h.log.Info("screen config get succeeded", zap.String("place_id", place.PlaceID), zap.String("place_name", place.PlaceName), zap.Int("bytes", len(data)))
	c.Data(http.StatusOK, "application/json; charset=utf-8", data)
}
