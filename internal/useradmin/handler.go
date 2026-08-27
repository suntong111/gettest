package useradmin

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Handler struct {
	repo *Repository
	log  *zap.Logger
}

func NewHandler(repo *Repository, log *zap.Logger) *Handler { return &Handler{repo: repo, log: log} }

func (h *Handler) ListUsers(c *gin.Context) {
	page, size, ok := pageParams(c)
	if !ok {
		return
	}
	ctx, cancel := timeout(c)
	defer cancel()
	total, items, err := h.repo.ListUsers(ctx, page, size)
	if err != nil {
		h.fail(c, "user list failed", err)
		return
	}
	h.log.Info("user list succeeded", zap.Int64("total", total), zap.Int("returned", len(items)))
	c.JSON(200, gin.H{"total": total, "userList": items})
}
func (h *Handler) CreateUser(c *gin.Context) {
	var in UserInput
	if err := c.ShouldBindJSON(&in); err != nil || len(in.Password) < 6 {
		bad(c, "用户参数错误")
		return
	}
	ctx, cancel := timeout(c)
	defer cancel()
	if err := h.repo.CreateUser(ctx, in); err != nil {
		h.repoError(c, "create user", err)
		return
	}
	h.log.Info("user created", zap.String("operator", operator(c)), zap.String("username", in.Username), zap.String("role_id", in.RoleID))
	c.JSON(200, gin.H{"msg": "新增成功"})
}
func (h *Handler) UpdateUser(c *gin.Context) {
	var in UserInput
	if err := c.ShouldBindJSON(&in); err != nil || in.UserID == "" {
		bad(c, "用户参数错误")
		return
	}
	ctx, cancel := timeout(c)
	defer cancel()
	if err := h.repo.UpdateUser(ctx, in); err != nil {
		h.repoError(c, "update user", err)
		return
	}
	h.log.Info("user updated", zap.String("operator", operator(c)), zap.String("user_id", in.UserID), zap.String("role_id", in.RoleID))
	c.JSON(200, gin.H{"msg": "修改成功"})
}
func (h *Handler) DeleteUser(c *gin.Context) {
	id := c.Query("id")
	if id == "" {
		bad(c, "用户ID不能为空")
		return
	}
	ctx, cancel := timeout(c)
	defer cancel()
	if err := h.repo.DeleteUser(ctx, id, operator(c)); err != nil {
		if err.Error() == "cannot delete current user" {
			c.JSON(409, gin.H{"msg": "不能删除当前登录用户"})
			return
		}
		h.repoError(c, "delete user", err)
		return
	}
	h.log.Info("user deleted", zap.String("operator", operator(c)), zap.String("user_id", id))
	c.JSON(200, gin.H{"msg": "删除成功"})
}

func (h *Handler) ListRoles(c *gin.Context) {
	page, size, ok := pageParams(c)
	if !ok {
		return
	}
	ctx, cancel := timeout(c)
	defer cancel()
	total, items, err := h.repo.ListRoles(ctx, page, size)
	if err != nil {
		h.fail(c, "role list failed", err)
		return
	}
	h.log.Info("role list succeeded", zap.Int64("total", total), zap.Int("returned", len(items)))
	c.JSON(200, gin.H{"total": total, "roleList": items})
}
func (h *Handler) CreateRole(c *gin.Context) {
	var in RoleInput
	if err := c.ShouldBindJSON(&in); err != nil {
		bad(c, "角色参数错误")
		return
	}
	ctx, cancel := timeout(c)
	defer cancel()
	if err := h.repo.CreateRole(ctx, in); err != nil {
		h.repoError(c, "create role", err)
		return
	}
	h.log.Info("role created", zap.String("operator", operator(c)), zap.String("role_name", in.RoleName), zap.Strings("rights", in.RightIDs))
	c.JSON(200, gin.H{"msg": "新增成功"})
}
func (h *Handler) UpdateRole(c *gin.Context) {
	var in RoleInput
	if err := c.ShouldBindJSON(&in); err != nil || in.RoleID == "" {
		bad(c, "角色参数错误")
		return
	}
	ctx, cancel := timeout(c)
	defer cancel()
	if err := h.repo.UpdateRole(ctx, in); err != nil {
		h.repoError(c, "update role", err)
		return
	}
	h.log.Info("role updated", zap.String("operator", operator(c)), zap.String("role_id", in.RoleID), zap.Strings("rights", in.RightIDs))
	c.JSON(200, gin.H{"msg": "修改成功"})
}
func (h *Handler) DeleteRole(c *gin.Context) {
	id := c.Query("id")
	if id == "" {
		bad(c, "角色ID不能为空")
		return
	}
	ctx, cancel := timeout(c)
	defer cancel()
	if err := h.repo.DeleteRole(ctx, id); err != nil {
		h.repoError(c, "delete role", err)
		return
	}
	h.log.Info("role deleted", zap.String("operator", operator(c)), zap.String("role_id", id))
	c.JSON(200, gin.H{"msg": "删除成功"})
}
func (h *Handler) ListRights(c *gin.Context) {
	page, size, ok := pageParams(c)
	if !ok {
		return
	}
	ctx, cancel := timeout(c)
	defer cancel()
	total, items, err := h.repo.ListRights(ctx, page, size)
	if err != nil {
		h.fail(c, "right list failed", err)
		return
	}
	h.log.Info("right list succeeded", zap.Int64("total", total), zap.Int("returned", len(items)))
	c.JSON(200, gin.H{"total": total, "rightList": items})
}

func pageParams(c *gin.Context) (int, int, bool) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		bad(c, "page参数错误")
		return 0, 0, false
	}
	size, err := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	if err != nil || size < 1 || size > 10000 {
		bad(c, "pageSize参数错误")
		return 0, 0, false
	}
	return page, size, true
}
func timeout(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), 5*time.Second)
}
func operator(c *gin.Context) string { v, _ := c.Get("user_id"); s, _ := v.(string); return s }
func bad(c *gin.Context, msg string) { c.JSON(http.StatusBadRequest, gin.H{"msg": msg}) }
func (h *Handler) fail(c *gin.Context, action string, err error) {
	h.log.Error(action, zap.Error(err))
	c.JSON(500, gin.H{"msg": "服务繁忙"})
}
func (h *Handler) repoError(c *gin.Context, action string, err error) {
	switch {
	case errors.Is(err, ErrDuplicate):
		c.JSON(409, gin.H{"msg": "名称已存在"})
	case errors.Is(err, ErrNotFound):
		c.JSON(404, gin.H{"msg": "数据不存在"})
	case errors.Is(err, ErrRoleInUse):
		c.JSON(409, gin.H{"msg": "角色正在被用户使用，不能删除"})
	case errors.Is(err, ErrInvalidRights):
		c.JSON(400, gin.H{"msg": "权限设置无效"})
	default:
		h.fail(c, action+" failed", err)
	}
}
