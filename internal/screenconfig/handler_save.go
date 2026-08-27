package screenconfig

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const maxDocumentBytes = 10 << 20

// Save 处理 POST /webMims/screenConfigFile，新增或覆盖指定区域的组态 JSON。
// @Summary 保存指定区域的组态页面文件
// @Tags 组态页面文件
// @Accept json
// @Produce json
// @Param fileName query string true "区域 placeId"
// @Param body body PageDocument true "完整组态页面 JSON"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 413 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/screenConfigFile [post]
func (h *Handler) Save(c *gin.Context) {
	var query FileQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		h.log.Warn("screen config save parameters rejected", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"msg": "组态文件参数错误"})
		return
	}
	data, err := io.ReadAll(io.LimitReader(c.Request.Body, maxDocumentBytes+1))
	if err != nil {
		h.writeError(c, "screen config body read", err)
		return
	}
	if len(data) > maxDocumentBytes {
		h.log.Warn("screen config body too large", zap.String("place_id", query.FileName), zap.Int("bytes", len(data)))
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"msg": "组态文件不能超过10MB"})
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	place, fileName, err := h.logic.Save(ctx, query.FileName, data)
	if err != nil {
		h.log.Warn("screen config save failed", zap.String("place_id", query.FileName), zap.Error(err))
		h.writeError(c, "screen config save", err)
		return
	}
	h.log.Info("screen config saved", zap.String("operator", operator(c)), zap.String("place_id", place.PlaceID), zap.String("place_name", place.PlaceName), zap.String("config_file", fileName), zap.Int("bytes", len(data)))
	c.JSON(http.StatusOK, gin.H{"msg": "保存成功"})
}
