package ingest

import (
	"fmt"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// SSEHub 管理前端告警订阅者，使用 Server-Sent Events 推送给浏览器。
// 选择 SSE 而非 WebSocket 是为了零额外依赖，且与现有 Gin 栈一致。
type SSEHub struct {
	mu          sync.RWMutex
	subscribers map[chan []byte]struct{}
}

// NewSSEHub 创建 SSE 广播中心。
func NewSSEHub() *SSEHub {
	return &SSEHub{subscribers: make(map[chan []byte]struct{})}
}

// Broadcast 向所有订阅者推送告警负载（非阻塞）。
func (s *SSEHub) Broadcast(payload []byte) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for ch := range s.subscribers {
		select {
		case ch <- payload:
		default:
		}
	}
}

// Register 作为 Gin 路由的 SSE 端点：前端连接后持续接收告警广播，直至断开。
func (s *SSEHub) Register(c *gin.Context) {
	ch := make(chan []byte, 16)
	s.mu.Lock()
	s.subscribers[ch] = struct{}{}
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.subscribers, ch)
		s.mu.Unlock()
	}()

	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Flush()

	keepAlive := time.NewTicker(15 * time.Second)
	defer keepAlive.Stop()
	for {
		select {
		case payload := <-ch:
			fmt.Fprintf(c.Writer, "event: alarm\ndata: %s\n\n", payload)
			c.Writer.Flush()
		case <-keepAlive.C:
			fmt.Fprintf(c.Writer, ": keep-alive\n\n")
			c.Writer.Flush()
		case <-c.Request.Context().Done():
			return
		}
	}
}
