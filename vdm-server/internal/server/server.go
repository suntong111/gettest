// Package server implements the HTTP compatibility surface recovered from vdm_main.
package server

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"webmims-vdm/internal/voice"
	"webmims-vdm/internal/ws"
)

// API implements the VDM HTTP routes used by WebMims and visible in the binary.
type API struct {
	store           *voice.Store
	hub             *ws.Hub
	voiceService    *voice.Service
	playbackService PlaybackService
	uploadMaxBytes  int64
	logger          *log.Logger
}

// PlaybackService 是历史录像接口依赖的独立业务层。
type PlaybackService interface {
	Start(voice.PlaybackRequest, string) (string, error)
}

// NewAPI creates a VDM compatibility handler.
func NewAPI(store *voice.Store, hub *ws.Hub, voiceService *voice.Service, playbackService PlaybackService, uploadMaxBytes int64, logger *log.Logger) http.Handler {
	api := &API{store: store, hub: hub, voiceService: voiceService, playbackService: playbackService, uploadMaxBytes: uploadMaxBytes, logger: logger}
	mux := http.NewServeMux()
	mux.Handle("/ws", hub)
	mux.HandleFunc("/vdm/voicefile", api.voiceFile)
	mux.HandleFunc("/vdm/playvoice", api.playVoice)
	mux.HandleFunc("/vdm/playback", api.playback)
	mux.HandleFunc("/vdm/extraction", api.extraction)
	mux.HandleFunc("/vdm/sample", api.sample)
	mux.HandleFunc("/vdm/match", api.match)
	mux.HandleFunc("/vdm/matches", api.matches)
	mux.HandleFunc("/vdm/debug/", api.debug)
	return recoverer(requestLogger(mux, logger), logger)
}

func (a *API) voiceFile(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		list := a.store.List()
		writeJSON(w, http.StatusOK, map[string]any{"total": len(list), "voiceFileList": list})
	case http.MethodPost:
		a.uploadVoiceFile(w, r)
	case http.MethodDelete:
		id := strings.TrimSpace(r.URL.Query().Get("id"))
		if id == "" {
			writeArgsError(w, "can't delete voice file, fileId is null")
			return
		}
		if err := a.store.Delete(id); err != nil {
			writeArgsError(w, "can't delete voice file, "+err.Error())
			return
		}
		w.WriteHeader(http.StatusOK)
	default:
		w.WriteHeader(http.StatusOK)
	}
}

func (a *API) uploadVoiceFile(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, a.uploadMaxBytes+1<<20)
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
	item, err := a.store.Add(header.Filename, file, a.uploadMaxBytes)
	if err != nil {
		writeArgsError(w, "can't post voice file, "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"fileName":   item.FileName,
		"desc":       item.Desc,
		"createTime": item.CreateTime.Format("2006-01-02 15:04:05"),
	})
}

func (a *API) playVoice(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusOK)
		return
	}
	var request voice.PlayRequest
	if err := decodeJSON(r, &request); err != nil {
		writeArgsError(w, "can't post play voice, "+err.Error())
		return
	}
	switch strings.ToLower(strings.TrimSpace(request.Method)) {
	case "talk":
		format, err := a.voiceService.StartTalk(request)
		if err != nil {
			writeArgsError(w, "can't post play voice, "+err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"format": format})
		return
	case "broadcast":
		format, err := a.voiceService.StartBroadcast(request)
		if err != nil {
			writeArgsError(w, "can't post play voice, "+err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"format": format})
		return
	case "filecast":
		format, err := a.voiceService.StartFilecast(request)
		if err != nil {
			writeArgsError(w, "can't post play voice, "+err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"format": format})
		return
	default:
		writeArgsError(w, "can't post play voice, play voice method "+request.Method+" not support")
		return
	}
}

func (a *API) playback(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusOK)
		return
	}
	var request voice.PlaybackRequest
	if err := decodeJSON(r, &request); err != nil {
		writeArgsError(w, "can't post playback, "+err.Error())
		return
	}
	id, _ := randomPlaybackID()
	playURL, err := a.playbackService.Start(request, id)
	if err != nil {
		writeArgsError(w, "can't post playback, "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"url": playURL, "format": request.Format})
}

func (a *API) extraction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusOK)
		return
	}
	var request map[string]any
	if err := decodeJSON(r, &request); err != nil {
		writeArgsError(w, "can't post feature, "+err.Error())
		return
	}
	extract, _ := request["extract"].(string)
	if strings.TrimSpace(extract) == "" {
		writeArgsError(w, "can't post feature, extrace not support ")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": []any{}})
}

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

func (a *API) match(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusOK)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"total": 0, "index": nil, "score": nil})
}

func (a *API) matches(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusOK)
		return
	}
	if err := r.ParseMultipartForm(2 << 20); err != nil {
		writeArgsError(w, "file max 2M")
		return
	}
	file, _, err := firstMultipartFile(r.MultipartForm)
	if err != nil {
		writeArgsError(w, "file max 2M")
		return
	}
	_ = file.Close()
	writeJSON(w, http.StatusOK, map[string]any{"total": 0, "data": []any{}})
}

func (a *API) debug(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }

func decodeJSON(r *http.Request, target any) error {
	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	if err := decoder.Decode(target); err != nil {
		return err
	}
	return nil
}

func firstMultipartFile(form *multipart.Form) (multipart.File, *multipart.FileHeader, error) {
	if form == nil {
		return nil, nil, errors.New("multipart form is nil")
	}
	for _, headers := range form.File {
		if len(headers) == 0 {
			continue
		}
		file, err := headers[0].Open()
		return file, headers[0], err
	}
	return nil, nil, errors.New("multipart file missing")
}

func randomPlaybackID() (string, error) {
	// Reuse the URL parser to keep the generated segment URL-safe and opaque.
	item := strconv.FormatInt(time.Now().UnixNano(), 36) + "-" + strconv.FormatInt(time.Now().UnixMicro(), 36)
	return url.PathEscape(item), nil
}

func writeArgsError(w http.ResponseWriter, message string) {
	writeJSON(w, http.StatusBadRequest, map[string]any{"code": "svrErrorArgs", "msg": message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	body, err := json.Marshal(value)
	if err != nil {
		http.Error(w, "json encode failed", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

func requestLogger(next http.Handler, logger *log.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		logger.Printf("method=%s path=%s duration=%s", r.Method, r.URL.Path, time.Since(started))
	})
}

func recoverer(next http.Handler, logger *log.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				logger.Printf("panic path=%s error=%v", r.URL.Path, recovered)
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
