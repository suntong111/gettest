// Package manage 复现原 live_server 的 10003 状态和 RTMP 转推控制接口。
package manage

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gwuhaolin/livego/protocol/rtmp"
	"github.com/gwuhaolin/livego/protocol/rtmp/rtmprelay"
	"go.uber.org/zap"
)

// Server 保存共享 RTMP 流注册表及转推会话。
type Server struct {
	stream   *rtmp.RtmpStream
	rtmpAddr string
	log      *zap.Logger
	mu       sync.Mutex
	sessions map[string]*rtmprelay.RtmpRelay
}

// New 创建 10003 管理服务。
func New(stream *rtmp.RtmpStream, rtmpAddr string, log *zap.Logger) *Server {
	return &Server{stream: stream, rtmpAddr: rtmpAddr, log: log, sessions: make(map[string]*rtmprelay.RtmpRelay)}
}

// Handler 注册原程序公开的 livstat、push 和 pull 路由，并为每次调用写 zap 日志。
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/stat/livestat", s.liveStat)
	mux.HandleFunc("/control/push", s.controlPush)
	mux.HandleFunc("/control/pull", s.controlPull)
	return s.requestLogger(mux)
}

type publisher struct {
	Key        string `json:"key"`
	URL        string `json:"url"`
	Clients    int    `json:"clients"`
	StreamID   uint32 `json:"streamId"`
	VideoBytes uint64 `json:"videoBytes"`
	VideoSpeed uint64 `json:"videoSpeed"`
	AudioBytes uint64 `json:"audioBytes"`
	AudioSpeed uint64 `json:"audioSpeed"`
}

type player struct {
	Key string `json:"key"`
	URL string `json:"Url"`
}

// liveStat 返回与当前原 live_main 一致的 publishers/players JSON。
func (s *Server) liveStat(w http.ResponseWriter, r *http.Request) {
	result := struct {
		Publishers []publisher `json:"publishers"`
		Players    []player    `json:"players"`
	}{Publishers: make([]publisher, 0), Players: make([]player, 0)}
	room := strings.TrimSpace(r.URL.Query().Get("room"))
	s.stream.GetStreams().Range(func(key, value any) bool {
		streamKey, ok := key.(string)
		if !ok || (room != "" && room != streamKey) {
			return true
		}
		stream, ok := value.(*rtmp.Stream)
		if !ok {
			return true
		}
		// 原 live_main 的 clients 至少包含 publisher 自身；VMS据此确认真正发布成功。
		clients := 1
		stream.GetWs().Range(func(_ any, value any) bool {
			if wrapped, ok := value.(*rtmp.PackWriterCloser); ok && wrapped.GetWriter() != nil {
				result.Players = append(result.Players, player{Key: streamKey, URL: wrapped.GetWriter().Info().UID})
			}
			return true
		})
		if reader, ok := stream.GetReader().(*rtmp.VirReader); ok {
			result.Publishers = append(result.Publishers, publisher{Key: streamKey, URL: reader.Info().URL, Clients: clients, StreamID: reader.ReadBWInfo.StreamId, VideoBytes: reader.ReadBWInfo.VideoDatainBytes, VideoSpeed: reader.ReadBWInfo.VideoSpeedInBytesperMS, AudioBytes: reader.ReadBWInfo.AudioDatainBytes, AudioSpeed: reader.ReadBWInfo.AudioSpeedInBytesperMS})
		}
		return true
	})
	writeJSON(w, http.StatusOK, result)
}

// controlPush 启停从本地流向远端 RTMP 的转推。
func (s *Server) controlPush(w http.ResponseWriter, r *http.Request) {
	s.controlRelay(w, r, true)
}

// controlPull 启停从远端 RTMP 到本地流的拉流。
func (s *Server) controlPull(w http.ResponseWriter, r *http.Request) {
	s.controlRelay(w, r, false)
}

// controlRelay 按原 oper/app/name/url 参数创建或停止 RTMP Relay。
func (s *Server) controlRelay(w http.ResponseWriter, r *http.Request, push bool) {
	query := r.URL.Query()
	operation, app, name, target := query.Get("oper"), query.Get("app"), query.Get("name"), query.Get("url")
	if (operation != "start" && operation != "stop") || app == "" || name == "" || target == "" {
		http.Error(w, "control parameter error", http.StatusBadRequest)
		return
	}
	mode := "pull"
	local := "rtmp://127.0.0.1" + normalizeRTMPAddr(s.rtmpAddr) + "/" + app + "/" + name
	source, destination := target, local
	if push {
		mode, source, destination = "push", local, target
	}
	key := mode + ":" + app + "/" + name
	s.mu.Lock()
	defer s.mu.Unlock()
	if operation == "stop" {
		relay := s.sessions[key]
		if relay == nil {
			http.Error(w, "session not found", http.StatusNotFound)
			return
		}
		relay.Stop()
		delete(s.sessions, key)
		writeJSON(w, http.StatusOK, map[string]string{"status": "stopped"})
		return
	}
	if s.sessions[key] != nil {
		writeJSON(w, http.StatusOK, map[string]string{"status": "running"})
		return
	}
	relay := rtmprelay.NewRtmpRelay(&source, &destination)
	if err := relay.Start(); err != nil {
		s.log.Error("live relay start failed", zap.String("mode", mode), zap.String("stream", app+"/"+name), zap.Error(err))
		http.Error(w, "relay start failed", http.StatusBadGateway)
		return
	}
	s.sessions[key] = relay
	writeJSON(w, http.StatusOK, map[string]string{"status": "started"})
}

// requestLogger 记录每一个 10003 管理接口，不记录可能带远端密钥的完整 URL。
func (s *Server) requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		s.log.Info("live manage request", zap.String("method", r.Method), zap.String("path", r.URL.Path), zap.Duration("duration", time.Since(started)))
	})
}

// normalizeRTMPAddr 把 0.0.0.0 监听地址转换为本机 Relay 可连接的端口形式。
func normalizeRTMPAddr(address string) string {
	index := strings.LastIndex(address, ":")
	if index < 0 {
		return ":10000"
	}
	return address[index:]
}

// writeJSON 输出稳定 JSON 响应。
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		_, _ = fmt.Fprint(w, "{}")
	}
}
