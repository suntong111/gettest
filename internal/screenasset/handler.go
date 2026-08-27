package screenasset

import (
	"errors"
	"net/http"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Handler 是组态图片上传与静态访问的 Gin 控制器。
type Handler struct {
	logic *Logic
	log   *zap.Logger
}

// NewHandler 创建组态图片控制器。
func NewHandler(logic *Logic, log *zap.Logger) *Handler { return &Handler{logic: logic, log: log} }

// Upload 处理 POST /webMims/upload 的 uploadfile 字段。
// @Summary 上传组态图片
// @Tags 组态图片
// @Accept multipart/form-data
// @Produce json
// @Param uploadfile formData file true "JPG、PNG或GIF图片，最大10MB"
// @Success 200 {object} UploadResult
// @Failure 400 {object} map[string]string
// @Failure 413 {object} map[string]string
// @Failure 415 {object} map[string]string
// @Router /webMims/upload [post]
func (h *Handler) Upload(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUploadSize+(1<<20))
	file, err := c.FormFile("uploadfile")
	if err != nil {
		h.respondError(c, ErrMissingFile)
		return
	}
	result, err := h.logic.Save(file)
	if err != nil {
		h.respondError(c, err)
		return
	}
	h.log.Info("组态图片上传成功", zap.String("operator", operator(c)), zap.String("path", result.Data))
	c.JSON(http.StatusOK, result)
}

// File 处理 GET /webMims/photos/screen/:name，仅返回服务生成的安全随机图片。
// @Summary 读取组态图片
// @Tags 组态图片
// @Param name path string true "服务生成的图片名"
// @Success 200 {file} binary
// @Failure 404 {object} map[string]string
// @Router /webMims/photos/screen/{name} [get]
func (h *Handler) File(c *gin.Context) {
	path, err := h.logic.Resolve(c.Param("name"))
	if err != nil {
		if !errors.Is(err, ErrNotFound) {
			h.log.Error("读取组态图片失败", zap.Error(err))
		}
		c.JSON(http.StatusNotFound, gin.H{"msg": ErrNotFound.Error()})
		return
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeFile(c.Writer, c.Request, filepath.Clean(path))
}

// respondError 将上传校验错误转换为稳定 HTTP 状态和前端可读消息。
func (h *Handler) respondError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrMissingFile):
		c.JSON(http.StatusBadRequest, gin.H{"msg": ErrMissingFile.Error()})
	case errors.Is(err, ErrTooLarge):
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"msg": ErrTooLarge.Error()})
	case errors.Is(err, ErrFileType):
		c.JSON(http.StatusUnsupportedMediaType, gin.H{"msg": ErrFileType.Error()})
	default:
		h.log.Error("保存组态图片失败", zap.Error(err), zap.Time("time", time.Now()))
		c.JSON(http.StatusInternalServerError, gin.H{"msg": "组态图片服务异常"})
	}
}

// operator 返回 RBAC 写入的当前操作人。
func operator(c *gin.Context) string {
	value, _ := c.Get("user_id")
	result, _ := value.(string)
	return result
}
