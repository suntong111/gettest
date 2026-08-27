package alarmquery

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// List handles GET /webMims/taskData for the alarm table and other alarm widgets.
// @Summary 查询报警列表
// @Tags 报警查询
// @Param page query int false "页码" default(1)
// @Param pageSize query int false "每页数量" default(7)
// @Param startTime query string false "开始时间"
// @Param endTime query string false "结束时间"
// @Param jobType query string false "报警类型"
// @Param deviceName query string false "报警主机"
// @Param placeId query string false "区域ID"
// @Param confirm query string false "处理结果"
// @Param alarmLevel query int false "报警等级"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/taskData [get]
func (h *Handler) List(c *gin.Context) {
	var filter QueryFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		h.log.Warn("alarm list parameters rejected", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"msg": "报警参数错误"})
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	total, items, err := h.logic.ListAlarms(ctx, filter)
	if err != nil {
		h.writeError(c, "alarm list", err)
		return
	}
	h.log.Info("alarm list succeeded", zap.Int64("total", total), zap.Int("returned", len(items)))
	c.JSON(http.StatusOK, gin.H{"total": total, "taskDataList": items})
}
