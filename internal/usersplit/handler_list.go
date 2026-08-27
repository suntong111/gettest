package usersplit

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// List 处理 GET /webMims/screen/userSplit，只返回当前登录用户自己的配置。
// @Summary 查询当前用户分屏配置
// @Tags 用户分屏配置
// @Param username query string true "当前登录用户名"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/screen/userSplit [get]
func (h *Handler) List(c *gin.Context) {
	username := strings.TrimSpace(c.Query("username"))
	ctx, cancel := requestContext(c)
	defer cancel()
	items, err := h.logic.ListCurrentUser(ctx, operator(c), username)
	if err != nil {
		h.writeError(c, "user split list", err)
		return
	}
	h.log.Info("user split list succeeded", zap.String("operator", operator(c)), zap.String("username", username), zap.Int("total", len(items)))
	c.JSON(http.StatusOK, gin.H{"total": len(items), "userSplitList": items})
}
