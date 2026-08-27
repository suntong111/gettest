package usersplit

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Save 处理 POST /webMims/screen/userSplit，新增或更新当前用户自己的布局。
// @Summary 保存当前用户分屏配置
// @Tags 用户分屏配置
// @Accept json
// @Produce json
// @Param body body SaveInput true "用户名和分屏编码"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/screen/userSplit [post]
func (h *Handler) Save(c *gin.Context) {
	var input SaveInput
	if err := c.ShouldBindJSON(&input); err != nil {
		h.log.Warn("user split save parameters rejected", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"msg": "用户分屏参数错误"})
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	uuid, err := h.logic.SaveCurrentUser(ctx, operator(c), input)
	if err != nil {
		h.writeError(c, "user split save", err)
		return
	}
	h.log.Info("user split saved", zap.String("operator", operator(c)), zap.String("username", input.Username), zap.String("uuid", uuid), zap.Int("split_type", input.SplitType), zap.Int("required_video_num", splitVideoNum(input.SplitType)))
	c.JSON(http.StatusOK, gin.H{"uuid": uuid})
}
