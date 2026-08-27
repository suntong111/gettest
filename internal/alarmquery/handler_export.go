package alarmquery

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Export handles GET /webMims/taskDataExport and returns a real XLSX binary.
// @Summary 导出报警历史
// @Tags 报警查询
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Success 200 {file} binary
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/taskDataExport [get]
func (h *Handler) Export(c *gin.Context) {
	var filter QueryFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"msg": "报警参数错误"})
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	data, err := h.logic.ExportAlarms(ctx, filter)
	if err != nil {
		h.writeError(c, "alarm export", err)
		return
	}
	filename := fmt.Sprintf("alarm-history-%s.xlsx", time.Now().Format("20060102150405"))
	c.Header("Content-Disposition", `attachment; filename="`+filename+`"`)
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
	h.log.Info("alarm export succeeded", zap.String("operator", operator(c)), zap.Int("bytes", len(data)))
}
