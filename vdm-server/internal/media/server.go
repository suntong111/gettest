// Package media manages the live HTTP-FLV streams produced from device playback callbacks.
package media

import (
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"
)

const pendingBufferLimit = 8 << 20

// Registry 保存 `/vdm/playback` 创建的短期 FLV 流。
type Registry struct {
	mu      sync.RWMutex
	streams map[string]*Stream
}

// Stream 是一个真实 ffmpeg FLV 输出与一个浏览器消费者之间的有界通道。
type Stream struct {
	mu       sync.Mutex
	pending  []byte
	attached bool
	chunks   chan []byte
	done     chan struct{}
	close    sync.Once
	err      error
}

// NewRegistry 创建历史录像流注册表。
func NewRegistry() *Registry { return &Registry{streams: make(map[string]*Stream)} }

// Create 注册新流，并在前端长期不拉取时自动释放硬件资源。
func (r *Registry) Create(id string) *Stream {
	stream := &Stream{chunks: make(chan []byte, 64), done: make(chan struct{})}
	r.mu.Lock()
	r.streams[id] = stream
	r.mu.Unlock()
	time.AfterFunc(30*time.Second, func() {
		stream.mu.Lock()
		unused := !stream.attached
		stream.mu.Unlock()
		if unused {
			stream.CloseWithError(errors.New("FLV client did not connect within 30 seconds"))
			r.Delete(id)
		}
	})
	return stream
}

// Delete 从注册表移除已经结束的流。
func (r *Registry) Delete(id string) {
	r.mu.Lock()
	delete(r.streams, id)
	r.mu.Unlock()
}

// Handler 提供健康检查和真实 HTTP-FLV 输出。
func (r *Registry) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("/live/", r.serveFLV)
	return mux
}

// Done 在浏览器断开、转封装结束或发生错误时关闭。
func (s *Stream) Done() <-chan struct{} { return s.done }

// Write 接收 ffmpeg 产生的真实 FLV 数据；前端连接前最多缓存 8 MiB。
func (s *Stream) Write(data []byte) (int, error) {
	copyData := append([]byte(nil), data...)
	s.mu.Lock()
	if s.err != nil {
		err := s.err
		s.mu.Unlock()
		return 0, err
	}
	if !s.attached {
		if len(s.pending)+len(copyData) > pendingBufferLimit {
			s.mu.Unlock()
			s.CloseWithError(errors.New("pending FLV buffer exceeded 8 MiB"))
			return 0, errors.New("pending FLV buffer exceeded 8 MiB")
		}
		s.pending = append(s.pending, copyData...)
		s.mu.Unlock()
		return len(data), nil
	}
	s.mu.Unlock()
	select {
	case s.chunks <- copyData:
		return len(data), nil
	case <-s.done:
		return 0, errors.New("FLV stream is closed")
	}
}

// CloseWithError 结束流并保存终止原因。
func (s *Stream) CloseWithError(err error) {
	s.close.Do(func() {
		s.mu.Lock()
		s.err = err
		s.mu.Unlock()
		close(s.done)
	})
}

func (r *Registry) serveFLV(w http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet || !strings.HasSuffix(request.URL.Path, ".flv") {
		http.NotFound(w, request)
		return
	}
	id := strings.TrimSuffix(strings.TrimPrefix(request.URL.Path, "/live/"), ".flv")
	r.mu.RLock()
	stream := r.streams[id]
	r.mu.RUnlock()
	if stream == nil {
		http.NotFound(w, request)
		return
	}
	stream.mu.Lock()
	if stream.attached {
		stream.mu.Unlock()
		http.Error(w, "FLV stream already has a client", http.StatusConflict)
		return
	}
	stream.attached = true
	pending := append([]byte(nil), stream.pending...)
	stream.pending = nil
	stream.mu.Unlock()

	w.Header().Set("Content-Type", "video/x-flv")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	if len(pending) > 0 {
		if _, err := w.Write(pending); err != nil {
			stream.CloseWithError(err)
			r.Delete(id)
			return
		}
	}
	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}
	defer func() {
		stream.CloseWithError(errors.New("FLV client disconnected"))
		r.Delete(id)
	}()
	for {
		select {
		case chunk := <-stream.chunks:
			if _, err := w.Write(chunk); err != nil {
				return
			}
			if flusher, ok := w.(http.Flusher); ok {
				flusher.Flush()
			}
		case <-stream.done:
			return
		case <-request.Context().Done():
			return
		}
	}
}
