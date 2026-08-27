// Package media 组装与原 live_main 同源的 RTMP、HTTP-FLV、HLS 和管理服务。
package media

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"sync"

	liveconfig "github.com/gwuhaolin/livego/configure"
	"github.com/gwuhaolin/livego/protocol/hls"
	"github.com/gwuhaolin/livego/protocol/rtmp"
	"go.uber.org/zap"
	"webmims-live/internal/config"
	"webmims-live/internal/httpflvcompat"
	"webmims-live/internal/manage"
)

// Server 保存共享流注册表及所有监听器。
type Server struct {
	cfg       config.Config
	log       *zap.Logger
	logLevel  zap.AtomicLevel
	stream    *rtmp.RtmpStream
	listeners []net.Listener
	servers   []*http.Server
	mu        sync.Mutex
}

// New 创建独立 live_server，不依赖 Gin、VMS 或数据库。
func New(cfg config.Config, log *zap.Logger, levels ...zap.AtomicLevel) *Server {
	// 原 live_main 接受 VMS 按 UUID 生成的流名，没有新版 LiveGo 的频道Key前置校验。
	liveconfig.Config.Set("rtmp_noauth", true)
	level := zap.NewAtomicLevelAt(zap.InfoLevel)
	if len(levels) > 0 {
		level = levels[0]
	}
	return &Server{cfg: cfg, log: log, logLevel: level, stream: rtmp.NewRtmpStream()}
}

// Run 启动四个原媒体端口并阻塞到退出或任一核心服务异常。
func (s *Server) Run(ctx context.Context) error {
	if err := os.MkdirAll(s.cfg.Live.Storage, 0o755); err != nil {
		return fmt.Errorf("create hls storage: %w", err)
	}
	hlsServer := hls.NewServer()
	if err := s.startTCP("hls", s.cfg.Live.HLSAddr, func(listener net.Listener) error { return hlsServer.Serve(listener) }); err != nil {
		return err
	}
	if err := s.startTCP("http-flv", s.cfg.Live.HTTPFLVAddr, func(listener net.Listener) error {
		return httpflvcompat.NewServer(s.stream, s.log).Serve(listener)
	}); err != nil {
		return err
	}
	manageHTTP := &http.Server{Addr: s.cfg.Live.ManageAddr, Handler: manage.New(s.stream, s.cfg.Live.RTMPAddr, s.log).Handler()}
	if err := s.startHTTP("manage", manageHTTP); err != nil {
		return err
	}
	adminHTTP := &http.Server{Addr: s.cfg.AdminAddr(), Handler: newAdminHandler(s.log, s.logLevel)}
	if err := s.startHTTP("admin", adminHTTP); err != nil {
		return err
	}
	rtmpListener, err := net.Listen("tcp", s.cfg.Live.RTMPAddr)
	if err != nil {
		return fmt.Errorf("listen rtmp %s: %w", s.cfg.Live.RTMPAddr, err)
	}
	s.addListener(rtmpListener)
	s.log.Info("live media server started", zap.String("rtmp", s.cfg.Live.RTMPAddr), zap.String("http_flv", s.cfg.Live.HTTPFLVAddr), zap.String("hls", s.cfg.Live.HLSAddr), zap.String("manage", s.cfg.Live.ManageAddr), zap.String("admin", s.cfg.AdminAddr()))
	errChannel := make(chan error, 1)
	go func() { errChannel <- rtmp.NewRtmpServer(s.stream, hlsServer).Serve(rtmpListener) }()
	select {
	case <-ctx.Done():
		s.Close()
		return nil
	case err := <-errChannel:
		s.Close()
		return fmt.Errorf("rtmp server stopped: %w", err)
	}
}

// Close 关闭全部监听器，供系统信号和测试回收端口。
func (s *Server) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, server := range s.servers {
		_ = server.Close()
	}
	for _, listener := range s.listeners {
		_ = listener.Close()
	}
}

// startTCP 启动 LiveGo 自身实现的 HTTP-FLV 或 HLS 服务。
func (s *Server) startTCP(name, address string, serve func(net.Listener) error) error {
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("listen %s %s: %w", name, address, err)
	}
	s.addListener(listener)
	go func() {
		if err := serve(listener); err != nil {
			s.log.Error("live protocol server stopped", zap.String("server", name), zap.Error(err))
		}
	}()
	return nil
}

// startHTTP 启动带显式 Handler 的管理 HTTP 服务。
func (s *Server) startHTTP(name string, server *http.Server) error {
	listener, err := net.Listen("tcp", server.Addr)
	if err != nil {
		return fmt.Errorf("listen %s %s: %w", name, server.Addr, err)
	}
	s.addListener(listener)
	s.mu.Lock()
	s.servers = append(s.servers, server)
	s.mu.Unlock()
	go func() {
		if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
			s.log.Error("live http server stopped", zap.String("server", name), zap.Error(err))
		}
	}()
	return nil
}

// addListener 记录待关闭的监听器。
func (s *Server) addListener(listener net.Listener) {
	s.mu.Lock()
	s.listeners = append(s.listeners, listener)
	s.mu.Unlock()
}

// newAdminHandler 复现原 6670 实际可用的版本和运行模式调试接口。
func newAdminHandler(log *zap.Logger, logLevel zap.AtomicLevel) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/zms/debug/test", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("level") == "version" {
			_, _ = fmt.Fprint(w, `"BuildTime:reproduced,Version:v1.0,StartTime:runtime"`)
		}
		log.Info("live admin debug test", zap.String("level", r.URL.Query().Get("level")))
	})
	mux.HandleFunc("/zms/debug/log", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		level := r.URL.Query().Get("level")
		if level != "debug" && level != "info" {
			http.Error(w, "invalid level", http.StatusBadRequest)
			return
		}
		if level == "debug" {
			logLevel.SetLevel(zap.DebugLevel)
		} else {
			logLevel.SetLevel(zap.InfoLevel)
		}
		w.WriteHeader(http.StatusOK)
		log.Info("live admin log level request", zap.String("level", level))
	})
	mux.HandleFunc("/zms/debug/release", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		model := r.URL.Query().Get("model")
		if model != "normal" && model != "release" {
			http.Error(w, "invalid model", http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
		log.Info("live admin release mode request", zap.String("model", model))
	})
	return mux
}
