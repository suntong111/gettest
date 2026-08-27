package systemset

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// ListVoiceFiles 处理 GET /vdm/voicefile，返回磁盘真实 PCM 文件。
// @Summary 查询广播 PCM 文件
// @Tags 系统设置
// @Success 200 {object} map[string]interface{}
// @Router /vdm/voicefile [get]
func (h *Handler) ListVoiceFiles(c *gin.Context) {
	entries, err := os.ReadDir(h.voiceDir)
	if err != nil && !os.IsNotExist(err) {
		h.writeError(c, "voice list", err)
		return
	}
	items := []VoiceFile{}
	for _, entry := range entries {
		if !entry.IsDir() && strings.EqualFold(filepath.Ext(entry.Name()), ".pcm") {
			items = append(items, VoiceFile{FileName: entry.Name(), Desc: entry.Name()})
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].FileName < items[j].FileName })
	h.log.Info("voice files listed", zap.String("operator", operator(c)), zap.Int("total", len(items)))
	c.JSON(http.StatusOK, gin.H{"total": len(items), "voiceFileList": items})
}

// UploadVoiceFile 处理 POST /vdm/voicefile，保存不超过 2MB 的 PCM 文件。
// @Summary 上传广播 PCM 文件
// @Tags 系统设置
// @Accept multipart/form-data
// @Param uploadfile formData file true "PCM 文件"
// @Router /vdm/voicefile [post]
func (h *Handler) UploadVoiceFile(c *gin.Context) {
	file, header, err := c.Request.FormFile("uploadfile")
	if err != nil || header.Size <= 0 || header.Size > 2*1024*1024 || !strings.EqualFold(filepath.Ext(header.Filename), ".pcm") {
		h.writeError(c, "voice upload", ErrInvalidParameter)
		return
	}
	defer file.Close()
	name := filepath.Base(header.Filename)
	if name == "." || name == "" {
		h.writeError(c, "voice upload", ErrInvalidParameter)
		return
	}
	if err := os.MkdirAll(h.voiceDir, 0750); err != nil {
		h.writeError(c, "voice mkdir", err)
		return
	}
	target := filepath.Join(h.voiceDir, name)
	out, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0640)
	if err != nil {
		h.writeError(c, "voice create", ErrInvalidParameter)
		return
	}
	_, copyErr := io.Copy(out, io.LimitReader(file, 2*1024*1024+1))
	closeErr := out.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(target)
		h.writeError(c, "voice save", copyErr)
		return
	}
	h.log.Info("voice file uploaded", zap.String("operator", operator(c)), zap.String("filename", name), zap.Int64("size", header.Size))
	c.JSON(http.StatusOK, gin.H{"fileName": name})
}

// DeleteVoiceFile 处理 DELETE /vdm/voicefile?id={fileName}。
// @Summary 删除广播 PCM 文件
// @Tags 系统设置
// @Param id query string true "文件名"
// @Router /vdm/voicefile [delete]
func (h *Handler) DeleteVoiceFile(c *gin.Context) {
	name := strings.TrimSpace(c.Query("id"))
	if name == "" || filepath.Base(name) != name || !strings.EqualFold(filepath.Ext(name), ".pcm") {
		h.writeError(c, "voice delete", ErrInvalidParameter)
		return
	}
	err := os.Remove(filepath.Join(h.voiceDir, name))
	if os.IsNotExist(err) {
		h.writeError(c, "voice delete", ErrNotFound)
		return
	}
	if err != nil {
		h.writeError(c, "voice delete", err)
		return
	}
	h.log.Info("voice file deleted", zap.String("operator", operator(c)), zap.String("filename", name))
	c.JSON(http.StatusOK, gin.H{"msg": "删除成功"})
}

// GetManual 处理 GET /webMims/manualFile，返回磁盘中真实存在的说明文件。
// @Summary 查看系统使用说明
// @Tags 系统设置
// @Produce application/pdf
// @Router /webMims/manualFile [get]
func (h *Handler) GetManual(c *gin.Context) {
	names := []string{"system-manual.pdf", "system-manual.docx", "system-manual.doc"}
	for _, name := range names {
		path := filepath.Join(h.manualDir, name)
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			h.log.Info("system manual downloaded", zap.String("operator", operator(c)), zap.String("filename", name))
			c.FileAttachment(path, name)
			return
		}
	}
	h.log.Warn("system manual missing", zap.String("directory", h.manualDir))
	h.writeError(c, "manual get", ErrNotFound)
}
