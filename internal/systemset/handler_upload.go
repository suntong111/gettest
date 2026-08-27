package systemset

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
)

// UploadDevicePosition 处理 POST /mims/position/uploadDevicePosition。
// @Summary 上传设备位置 XLSX
// @Tags 系统设置
// @Accept multipart/form-data
// @Param uploadfile formData file true "XLSX 文件"
// @Router /mims/position/uploadDevicePosition [post]
func (h *Handler) UploadDevicePosition(c *gin.Context) { h.uploadExcel(c, "devicePosition") }

// UploadPositionRelation 处理 POST /mims/position/uploadPositionRelation。
// @Summary 上传设备关联 XLSX
// @Tags 系统设置
// @Accept multipart/form-data
// @Param uploadfile formData file true "XLSX 文件"
// @Router /mims/position/uploadPositionRelation [post]
func (h *Handler) UploadPositionRelation(c *gin.Context) { h.uploadExcel(c, "positionRelation") }

// UploadPositionAnalysis 处理 POST /mims/position/uploadPositionAnalysis。
// @Summary 上传位置分析 XLSX
// @Tags 系统设置
// @Accept multipart/form-data
// @Param uploadfile formData file true "XLSX 文件"
// @Router /mims/position/uploadPositionAnalysis [post]
func (h *Handler) UploadPositionAnalysis(c *gin.Context) { h.uploadExcel(c, "positionAnalysis") }

// UploadStandbyIP 处理 POST /webMims/device/uploadStandbyIp。
// @Summary 上传备用 IP XLSX
// @Tags 系统设置
// @Accept multipart/form-data
// @Param uploadfile formData file true "XLSX 文件"
// @Router /webMims/device/uploadStandbyIp [post]
func (h *Handler) UploadStandbyIP(c *gin.Context) { h.uploadExcel(c, "standbyIp") }

// uploadExcel 统一读取上传字段并调用各类型独立导入规则。
func (h *Handler) uploadExcel(c *gin.Context, kind string) {
	file, header, err := c.Request.FormFile("uploadfile")
	if err != nil {
		h.writeError(c, "excel upload", ErrInvalidParameter)
		return
	}
	defer file.Close()
	ctx, cancel := requestContext(c)
	defer cancel()
	count, err := h.logic.ImportExcel(ctx, file, header, kind)
	if err != nil {
		h.writeError(c, "excel import", err)
		return
	}
	h.log.Info("system setting excel imported", zap.String("operator", operator(c)), zap.String("kind", kind), zap.String("filename", header.Filename), zap.Int("rows", count))
	c.JSON(http.StatusOK, gin.H{"msg": "上传成功", "total": count})
}
