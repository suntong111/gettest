package logmanage

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
)

// List 处理 GET /webMims/syslog，返回前端要求的 list 和 total。
// @Summary 分页查询系统操作日志
// @Tags 日志管理
// @Param page query int false "页码"
// @Param pageSize query int false "每页数量"
// @Param username query string false "用户名"
// @Param startDate query string false "开始日期 YYYY-MM-DD"
// @Param endDate query string false "结束日期 YYYY-MM-DD"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/syslog [get]
func (h *Handler) List(c *gin.Context) {
	var filter QueryFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		h.writeError(c, "syslog bind", ErrInvalidParameter)
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	total, items, err := h.logic.ListLogs(ctx, filter)
	if err != nil {
		h.writeError(c, "syslog list", err)
		return
	}
	h.log.Info("syslog listed", zap.String("operator", operator(c)), zap.String("username", filter.Username), zap.String("start_date", filter.StartDate), zap.String("end_date", filter.EndDate), zap.Int("total", total), zap.Int("returned", len(items)))
	c.JSON(http.StatusOK, gin.H{"total": total, "list": items})
}
