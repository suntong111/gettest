package area

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Handler exposes the areaManage HTTP contract through Gin.
type Handler struct {
	repo *Repository
	log  *zap.Logger
}

// NewHandler creates the area HTTP handler.
func NewHandler(repo *Repository, log *zap.Logger) *Handler { return &Handler{repo: repo, log: log} }

// List handles GET /webMims/place and returns the flat placeList expected by Vue.
// @Summary 查询区域列表
// @Tags 区域管理
// @Param page query int false "页码" default(1)
// @Param pageSize query int false "每页数量" default(1000)
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/place [get]
func (h *Handler) List(c *gin.Context) {
	page, pageSize, ok := pageParams(c)
	if !ok {
		h.log.Warn("area list parameters rejected", zap.String("query", c.Request.URL.RawQuery))
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	total, items, err := h.repo.List(ctx, page, pageSize)
	if err != nil {
		h.fail(c, "area list failed", err)
		return
	}
	h.log.Info("area list succeeded", zap.Int64("total", total), zap.Int("returned", len(items)))
	c.JSON(http.StatusOK, gin.H{"total": total, "placeList": items})
}

// Create handles POST /webMims/place and inserts a new area from the existing form payload.
// @Summary 新增区域
// @Tags 区域管理
// @Accept json
// @Produce json
// @Param body body PlaceInput true "区域表单"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/place [post]
func (h *Handler) Create(c *gin.Context) {
	var in PlaceInput
	if err := c.ShouldBindJSON(&in); err != nil || strings.TrimSpace(in.Name) == "" || !validFlag(in.MainPage) || !validFlag(in.KeyPlace) {
		h.log.Warn("area create parameters rejected", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"msg": "区域参数错误"})
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	if err := h.repo.Create(ctx, in); err != nil {
		h.repoError(c, "area create", err)
		return
	}
	h.log.Info("area created", zap.String("operator", operator(c)), zap.String("name", strings.TrimSpace(in.Name)), zap.String("parent_id", stringValue(in.PID)))
	c.JSON(http.StatusOK, gin.H{"msg": "新增成功"})
}

// Update handles PUT /webMims/place and updates the area identified by placeId.
// @Summary 修改区域
// @Tags 区域管理
// @Accept json
// @Produce json
// @Param body body PlaceInput true "包含 placeId 的区域表单"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/place [put]
func (h *Handler) Update(c *gin.Context) {
	var in PlaceInput
	if err := c.ShouldBindJSON(&in); err != nil || in.PlaceID == "" || strings.TrimSpace(in.Name) == "" || !validFlag(in.MainPage) || !validFlag(in.KeyPlace) {
		h.log.Warn("area update parameters rejected", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"msg": "区域参数错误"})
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	if err := h.repo.Update(ctx, in); err != nil {
		h.repoError(c, "area update", err)
		return
	}
	h.log.Info("area updated", zap.String("operator", operator(c)), zap.String("place_id", in.PlaceID), zap.String("parent_id", stringValue(in.PID)))
	c.JSON(http.StatusOK, gin.H{"msg": "修改成功"})
}

// Delete handles DELETE /webMims/place?id={placeId} and removes an unused leaf area.
// @Summary 删除区域
// @Tags 区域管理
// @Param id query string true "区域 placeId"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/place [delete]
func (h *Handler) Delete(c *gin.Context) {
	id := strings.TrimSpace(c.Query("id"))
	if id == "" {
		h.log.Warn("area delete parameters rejected")
		c.JSON(http.StatusBadRequest, gin.H{"msg": "区域ID不能为空"})
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	if err := h.repo.Delete(ctx, id); err != nil {
		h.repoError(c, "area delete", err)
		return
	}
	h.log.Info("area deleted", zap.String("operator", operator(c)), zap.String("place_id", id))
	c.JSON(http.StatusOK, gin.H{"msg": "删除成功"})
}

func pageParams(c *gin.Context) (int, int, bool) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"msg": "page参数错误"})
		return 0, 0, false
	}
	pageSize, err := strconv.Atoi(c.DefaultQuery("pageSize", "1000"))
	if err != nil || pageSize < 1 || pageSize > 10000 {
		c.JSON(http.StatusBadRequest, gin.H{"msg": "pageSize参数错误"})
		return 0, 0, false
	}
	return page, pageSize, true
}

func requestContext(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), 5*time.Second)
}

func validFlag(value *int) bool { return value == nil || *value == 0 || *value == 1 }

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func operator(c *gin.Context) string {
	value, _ := c.Get("user_id")
	userID, _ := value.(string)
	return userID
}

func (h *Handler) fail(c *gin.Context, action string, err error) {
	h.log.Error(action, zap.Error(err))
	c.JSON(http.StatusInternalServerError, gin.H{"msg": "服务繁忙"})
}

func (h *Handler) repoError(c *gin.Context, action string, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"msg": "区域不存在"})
	case errors.Is(err, ErrDuplicate):
		c.JSON(http.StatusConflict, gin.H{"msg": "同一上级下区域名称已存在"})
	case errors.Is(err, ErrInvalidParent):
		c.JSON(http.StatusBadRequest, gin.H{"msg": "上级区域不存在"})
	case errors.Is(err, ErrCycle):
		c.JSON(http.StatusConflict, gin.H{"msg": "上级区域不能是自身或自身的下级"})
	case errors.Is(err, ErrHasChildren):
		c.JSON(http.StatusConflict, gin.H{"msg": "区域存在下级区域，不能删除"})
	case errors.Is(err, ErrInUse):
		c.JSON(http.StatusConflict, gin.H{"msg": "区域正在被设备或任务使用，不能删除"})
	default:
		h.fail(c, action+" failed", err)
	}
}
