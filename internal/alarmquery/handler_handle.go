package alarmquery

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Handle handles PUT /webMims/taskData for confirm, recover and false-alarm actions.
// @Summary 处理报警
// @Tags 报警查询
// @Accept json
// @Produce json
// @Param body body HandleInput true "报警处理信息"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/taskData [put]
func (h *Handler) Handle(c *gin.Context) {
	var input HandleInput
	if err := c.ShouldBindJSON(&input); err != nil {
		h.log.Warn("alarm handle parameters rejected", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"msg": "报警参数错误"})
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	if err := h.logic.HandleAlarm(ctx, input); err != nil {
		h.writeError(c, "alarm handle", err)
		return
	}
	h.log.Info("alarm handled", zap.String("operator", operator(c)), zap.String("alarm_uuid", input.UUID), zap.String("command", input.Cmd), zap.Int("alarm_level", input.AlarmLevel))
	c.JSON(http.StatusOK, gin.H{"msg": "操作成功"})
}
