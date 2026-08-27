package machineposition

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Get 处理 GET /webMims/position/machinePosition，返回首次加载所需的最新采煤机状态。
// @Summary 查询最新采煤机位置和关联摄像机
// @Tags 采煤机位置
// @Produce json
// @Success 200 {object} Response
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/position/machinePosition [get]
func (h *Handler) Get(c *gin.Context) {
	ctx, cancel := requestContext(c)
	defer cancel()
	response, err := h.logic.Get(ctx)
	if err != nil {
		h.writeError(c, err)
		return
	}
	h.log.Info("machine position listed", zap.String("operator", operator(c)), zap.Int("position", response.MachinePosition), zap.Int("direction", response.Direction), zap.String("machine_status", response.MachineStatus), zap.String("sprag_device_uuid", response.SpragDeviceUUID), zap.String("back_sprag_device_uuid", response.BackSpragDeviceUUID))
	c.JSON(http.StatusOK, response)
}
