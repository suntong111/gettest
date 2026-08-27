package httpflvcompat

import (
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/gwuhaolin/livego/av"
	"github.com/gwuhaolin/livego/protocol/rtmp"
	"go.uber.org/zap"
)

// Server 复现原live_main的HTTP-FLV路由，并使用本项目的时间戳兼容Writer。
type Server struct {
	handler av.Handler
	log     *zap.Logger
}

type streamInfo struct {
	Key string `json:"key"`
	ID  string `json:"id"`
}

type streamStatus struct {
	Publishers []streamInfo `json:"publishers"`
	Players    []streamInfo `json:"players"`
}

// NewServer 创建只服务当前RTMP共享流的HTTP-FLV服务器。
func NewServer(handler av.Handler, log *zap.Logger) *Server {
	return &Server{handler: handler, log: log}
}

// Serve 在给定监听器上提供FLV和兼容的/streams查询。
func (s *Server) Serve(listener net.Listener) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/streams", s.handleStreams)
	mux.HandleFunc("/", s.handleFLV)
	return http.Serve(listener, mux)
}

// handleStreams 返回公开LiveGo原HTTP-FLV服务已有的流列表格式。
func (s *Server) handleStreams(response http.ResponseWriter, request *http.Request) {
	response.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(response).Encode(s.streams())
}

// handleFLV 校验路径和publisher后，把客户端注册到RTMP共享流。
func (s *Server) handleFLV(response http.ResponseWriter, request *http.Request) {
	started := time.Now()
	path := strings.TrimSuffix(strings.TrimLeft(request.URL.Path, "/"), ".flv")
	parts := strings.SplitN(path, "/", 2)
	if !strings.HasSuffix(request.URL.Path, ".flv") || len(parts) != 2 {
		http.Error(response, "invalid path", http.StatusBadRequest)
		return
	}
	if !s.hasPublisher(path) {
		http.Error(response, "invalid path", http.StatusNotFound)
		return
	}

	response.Header().Set("Access-Control-Allow-Origin", "*")
	response.Header().Set("Content-Type", "application/octet-stream")
	writer := NewWriter(parts[0], parts[1], request.URL.String(), response)
	s.handler.HandleWriter(writer)
	writer.Wait()
	s.log.Info("http-flv client finished",
		zap.String("stream", path),
		zap.String("client_ip", request.RemoteAddr),
		zap.Duration("duration", time.Since(started)),
	)
}

// streams 从RTMP共享流读取publisher和player，不伪造运行状态。
func (s *Server) streams() streamStatus {
	status := streamStatus{Publishers: make([]streamInfo, 0), Players: make([]streamInfo, 0)}
	rtmpStream, ok := s.handler.(*rtmp.RtmpStream)
	if !ok || rtmpStream == nil {
		return status
	}
	rtmpStream.GetStreams().Range(func(key, value any) bool {
		stream, ok := value.(*rtmp.Stream)
		if !ok {
			return true
		}
		if reader := stream.GetReader(); reader != nil {
			status.Publishers = append(status.Publishers, streamInfo{Key: key.(string), ID: reader.Info().UID})
		}
		stream.GetWs().Range(func(_ any, value any) bool {
			packed, ok := value.(*rtmp.PackWriterCloser)
			if ok && packed.GetWriter() != nil {
				status.Players = append(status.Players, streamInfo{Key: key.(string), ID: packed.GetWriter().Info().UID})
			}
			return true
		})
		return true
	})
	return status
}

// hasPublisher 确认请求流已经由真实RTMP publisher发布。
func (s *Server) hasPublisher(expected string) bool {
	for _, publisher := range s.streams().Publishers {
		if publisher.Key == expected {
			return true
		}
	}
	return false
}
