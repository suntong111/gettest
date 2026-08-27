// Package server 实现从原 NMM 二进制实测恢复的 HTTP 接口。
package server

import (
	"encoding/json"
	"fmt"
	"log"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"time"

	"webmims-nmm/internal/logic"
	"webmims-nmm/internal/model"
)

// API 保存 HTTP 层依赖。
type API struct {
	logic          *logic.Service
	uploadMaxBytes int64
	logger         *log.Logger
}

// New 创建与原 NMM 路由兼容的处理器。
func New(service *logic.Service, uploadMaxBytes int64, logger *log.Logger) http.Handler {
	api := &API{logic: service, uploadMaxBytes: uploadMaxBytes, logger: logger}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", api.health)
	mux.HandleFunc("/vdm/voicefile", api.voiceFile)
	mux.HandleFunc("/vdm/playvoice", api.playVoice)
	mux.HandleFunc("/vdm/playback", api.playback)
	mux.HandleFunc("/vdm/extraction", api.extraction)
	mux.HandleFunc("/vdm/sample", api.sample)
	mux.HandleFunc("/vdm/match", api.match)
	mux.HandleFunc("/vdm/matches", api.matches)
	mux.HandleFunc("/vdm/debug/", api.debug)
	return api.logRequest(mux)
}

// health 提供复现服务自身的存活检查，不改变原 `/vdm/*` 契约。
func (a *API) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "service": "nmm-reproduced"})
}

// voiceFile 处理语音文件列表、上传和删除三个独立动作。
func (a *API) voiceFile(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		items := a.logic.ListVoiceFiles()
		if len(items) == 0 {
			writeJSON(w, http.StatusOK, map[string]any{"total": 0, "voiceFileList": nil})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"total": len(items), "voiceFileList": items})
	case http.MethodPost:
		a.uploadVoiceFile(w, r)
	case http.MethodDelete:
		a.deleteVoiceFile(w, r)
	default:
		w.WriteHeader(http.StatusOK)
	}
}

// uploadVoiceFile 保存 multipart 字段 uploadfile，限制与原 NMM 相同为 8 MiB。
func (a *API) uploadVoiceFile(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, a.uploadMaxBytes+(1<<20))
	if err := r.ParseMultipartForm(a.uploadMaxBytes); err != nil {
		writeArgsError(w, "file max 8M:"+err.Error())
		return
	}
	file, header, err := r.FormFile("uploadfile")
	if err != nil {
		writeArgsError(w, "file max 8M:"+err.Error())
		return
	}
	defer file.Close()
	item, err := a.logic.SaveVoiceFile(header.Filename, file, a.uploadMaxBytes)
	if err != nil {
		writeArgsError(w, "can't post voice file, "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, item)
}

// deleteVoiceFile 根据查询参数 id 删除语音文件。
func (a *API) deleteVoiceFile(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if id == "" {
		writeArgsError(w, "can't delete voice file, fileId is null")
		return
	}
	if err := a.logic.DeleteVoiceFile(id); err != nil {
		writeArgsError(w, "can't delete voice file, "+err.Error())
		return
	}
	w.WriteHeader(http.StatusOK)
}

// playVoice 复现原 NMM 的占位行为：解析请求但不伪称已调用硬件。
func (a *API) playVoice(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusOK)
		return
	}
	var input model.PlayVoiceRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&input); err != nil {
		writeArgsError(w, "can't parse body, "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"format": ""})
}

// playback 复现原 NMM 未连接真实录像服务时的空结果。
func (a *API) playback(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusOK)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"url": "", "format": ""})
}

// extraction 返回原 NMM 对未配置特征提取器的明确错误。
func (a *API) extraction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusOK)
		return
	}
	writeArgsError(w, "can't post feature, extrace not support ")
}

// sample 返回原 NMM 的分页空样本集合。
func (a *API) sample(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusOK)
		return
	}
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil {
		writeArgsError(w, "get page error, "+err.Error())
		return
	}
	pageSize, err := strconv.Atoi(r.URL.Query().Get("pageSize"))
	if err != nil {
		writeArgsError(w, "get pageSize error, "+err.Error())
		return
	}
	if page < 0 || pageSize <= 0 {
		writeArgsError(w, "get sample page arguments invalid")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"total": 0, "data": nil})
}

// match 返回原 NMM 未配置算法服务时的空匹配结果。
func (a *API) match(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusOK)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"total": 0, "index": nil, "score": nil})
}

// matches 校验 2 MiB multipart 文件并返回原 NMM 的空批量匹配结果。
func (a *API) matches(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusOK)
		return
	}
	if err := r.ParseMultipartForm(2 << 20); err != nil {
		writeArgsError(w, "file max 2M")
		return
	}
	file, err := firstFile(r.MultipartForm)
	if err != nil {
		writeArgsError(w, "file max 2M")
		return
	}
	_ = file.Close()
	writeJSON(w, http.StatusOK, map[string]any{"total": 0, "data": []any{}})
}

// debug 保留原 NMM 调试路由的空 200 响应。
func (a *API) debug(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }

// firstFile 取得 multipart 中第一个文件。
func firstFile(form *multipart.Form) (multipart.File, error) {
	if form == nil {
		return nil, fmt.Errorf("multipart form is nil")
	}
	for _, headers := range form.File {
		if len(headers) > 0 {
			return headers[0].Open()
		}
	}
	return nil, fmt.Errorf("multipart file missing")
}

// writeArgsError 输出原服务统一的参数错误格式。
func writeArgsError(w http.ResponseWriter, message string) {
	writeJSON(w, http.StatusBadRequest, map[string]string{"code": "svrErrorArgs", "msg": message})
}

// writeJSON 输出紧凑 JSON，保持前端可直接解构的格式。
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

// logRequest 记录每个接口的方法、路径和耗时。
func (a *API) logRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		a.logger.Printf("method=%s path=%s duration=%s", r.Method, r.URL.Path, time.Since(started))
	})
}
