package logmanage

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
	"time"
)

// Export 处理 GET /webMims/syslogExport，按当前筛选条件导出全部日志。
// @Summary 导出系统操作日志
// @Tags 日志管理
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param username query string false "用户名"
// @Param startDate query string false "开始日期 YYYY-MM-DD"
// @Param endDate query string false "结束日期 YYYY-MM-DD"
// @Success 200 {file} binary
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/syslogExport [get]
func (h *Handler) Export(c *gin.Context) {
	var filter QueryFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		h.writeError(c, "syslog export bind", ErrInvalidParameter)
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	data, total, err := h.logic.ExportLogs(ctx, filter)
	if err != nil {
		h.writeError(c, "syslog export", err)
		return
	}
	filename := fmt.Sprintf("system-log-%s.xlsx", time.Now().Format("20060102150405"))
	c.Header("Content-Disposition", `attachment; filename="`+filename+`"`)
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
	h.log.Info("syslog exported", zap.String("operator", operator(c)), zap.Int("total", total), zap.Int("bytes", len(data)))
}
