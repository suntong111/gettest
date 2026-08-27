// Package ws provides the binary WebSocket endpoint used by the existing intercom UI.
package ws

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
)

const websocketGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

// Hub tracks connected browsers and broadcasts binary PCM frames.
type Hub struct {
	mu           sync.RWMutex
	clients      map[*client]struct{}
	maxFrame     int64
	logger       *log.Logger
	onConnect    func() (uint64, error)
	onBinary     func(uint64, []byte) error
	onDisconnect func(uint64)
}

type client struct {
	conn net.Conn
	mu   sync.Mutex
}

// NewHub creates a WebSocket hub with a strict per-frame byte limit.
func NewHub(maxFrame int64, logger ...*log.Logger) *Hub {
	hub := &Hub{clients: make(map[*client]struct{}), maxFrame: maxFrame}
	if len(logger) > 0 {
		hub.logger = logger[0]
	}
	return hub
}

// SetHandlers 绑定语音业务层；前端协议没有会话 ID，因此同一时刻只允许一个硬件会话。
func (h *Hub) SetHandlers(onConnect func() (uint64, error), onBinary func(uint64, []byte) error, onDisconnect func(uint64)) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.onConnect = onConnect
	h.onBinary = onBinary
	h.onDisconnect = onDisconnect
}

// ServeHTTP performs the RFC 6455 upgrade and relays binary messages.
func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet || !headerToken(r.Header, "Connection", "upgrade") || !strings.EqualFold(strings.TrimSpace(r.Header.Get("Upgrade")), "websocket") {
		http.Error(w, "not websocket protocol", http.StatusBadRequest)
		return
	}
	key := strings.TrimSpace(r.Header.Get("Sec-WebSocket-Key"))
	if key == "" || strings.TrimSpace(r.Header.Get("Sec-WebSocket-Version")) != "13" {
		http.Error(w, "bad websocket handshake", http.StatusBadRequest)
		return
	}
	h.mu.RLock()
	onConnect := h.onConnect
	h.mu.RUnlock()
	var generation uint64
	if onConnect != nil {
		var err error
		generation, err = onConnect()
		if err != nil {
			h.logf("websocket attach rejected remote=%s error=%v", r.RemoteAddr, err)
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		defer func() {
			h.mu.RLock()
			onDisconnect := h.onDisconnect
			h.mu.RUnlock()
			if onDisconnect != nil {
				onDisconnect(generation)
			}
		}()
	}
	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "websocket hijacking unavailable", http.StatusInternalServerError)
		return
	}
	conn, rw, err := hijacker.Hijack()
	if err != nil {
		return
	}
	acceptHash := sha1.Sum([]byte(key + websocketGUID))
	_, err = fmt.Fprintf(rw, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n", base64.StdEncoding.EncodeToString(acceptHash[:]))
	if err != nil || rw.Flush() != nil {
		_ = conn.Close()
		return
	}
	c := &client{conn: conn}
	h.add(c)
	defer func() {
		h.remove(c)
		_ = conn.Close()
	}()
	for {
		opcode, payload, err := readFrame(rw.Reader, h.maxFrame)
		if err != nil {
			h.logf("websocket read ended generation=%d remote=%s error=%v", generation, r.RemoteAddr, err)
			return
		}
		switch opcode {
		case 0x1, 0x2:
			h.mu.RLock()
			onBinary := h.onBinary
			h.mu.RUnlock()
			if onBinary == nil {
				h.logf("websocket PCM handler missing generation=%d", generation)
				_ = c.writeClose(1011, "PCM handler unavailable")
				return
			}
			if err := onBinary(generation, payload); err != nil {
				h.logf("websocket PCM write failed generation=%d bytes=%d error=%v", generation, len(payload), err)
				_ = c.writeClose(1011, "PCM write failed")
				return
			}
		case 0x8:
			_ = c.writeFrame(0x8, nil)
			return
		case 0x9:
			if err := c.writeFrame(0xA, payload); err != nil {
				return
			}
		case 0xA:
		default:
			return
		}
	}
}

// writeClose 发送包含标准关闭码和简短原因的关闭帧。
func (c *client) writeClose(code uint16, reason string) error {
	payload := make([]byte, 2+len(reason))
	binary.BigEndian.PutUint16(payload[:2], code)
	copy(payload[2:], reason)
	return c.writeFrame(0x8, payload)
}

// logf 通过 VDM 主日志记录 WebSocket 生命周期错误。
func (h *Hub) logf(format string, values ...any) {
	if h.logger != nil {
		h.logger.Printf(format, values...)
	}
}

// Broadcast 把设备语音回调的 PCM 发送给当前浏览器。
func (h *Hub) Broadcast(payload []byte) {
	h.mu.RLock()
	clients := make([]*client, 0, len(h.clients))
	for c := range h.clients {
		clients = append(clients, c)
	}
	h.mu.RUnlock()
	for _, c := range clients {
		if err := c.writeFrame(0x2, payload); err != nil {
			h.remove(c)
			_ = c.conn.Close()
		}
	}
}

// Close disconnects all WebSocket clients during graceful shutdown.
func (h *Hub) Close() {
	h.mu.Lock()
	clients := make([]*client, 0, len(h.clients))
	for c := range h.clients {
		clients = append(clients, c)
		delete(h.clients, c)
	}
	h.mu.Unlock()
	for _, c := range clients {
		_ = c.conn.Close()
	}
}

func (h *Hub) add(c *client) {
	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()
}

func (h *Hub) remove(c *client) {
	h.mu.Lock()
	delete(h.clients, c)
	h.mu.Unlock()
}

func (c *client) writeFrame(opcode byte, payload []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	var header [10]byte
	header[0] = 0x80 | opcode
	length := len(payload)
	var headerLen int
	switch {
	case length <= 125:
		header[1] = byte(length)
		headerLen = 2
	case length <= 65535:
		header[1] = 126
		binary.BigEndian.PutUint16(header[2:4], uint16(length))
		headerLen = 4
	default:
		header[1] = 127
		binary.BigEndian.PutUint64(header[2:10], uint64(length))
		headerLen = 10
	}
	if _, err := c.conn.Write(header[:headerLen]); err != nil {
		return err
	}
	_, err := c.conn.Write(payload)
	return err
}

func readFrame(r *bufio.Reader, maxFrame int64) (byte, []byte, error) {
	first, err := r.ReadByte()
	if err != nil {
		return 0, nil, err
	}
	second, err := r.ReadByte()
	if err != nil {
		return 0, nil, err
	}
	if first&0x80 == 0 {
		return 0, nil, errors.New("fragmented websocket frames are unsupported")
	}
	opcode := first & 0x0f
	masked := second&0x80 != 0
	length := int64(second & 0x7f)
	switch length {
	case 126:
		var extended [2]byte
		if _, err := io.ReadFull(r, extended[:]); err != nil {
			return 0, nil, err
		}
		length = int64(binary.BigEndian.Uint16(extended[:]))
	case 127:
		var extended [8]byte
		if _, err := io.ReadFull(r, extended[:]); err != nil {
			return 0, nil, err
		}
		value := binary.BigEndian.Uint64(extended[:])
		if value > uint64(^uint(0)>>1) {
			return 0, nil, errors.New("websocket frame length overflow")
		}
		length = int64(value)
	}
	if length < 0 || length > maxFrame {
		return 0, nil, errors.New("websocket frame too large")
	}
	var mask [4]byte
	if masked {
		if _, err := io.ReadFull(r, mask[:]); err != nil {
			return 0, nil, err
		}
	}
	payload := make([]byte, int(length))
	if _, err := io.ReadFull(r, payload); err != nil {
		return 0, nil, err
	}
	if masked {
		for i := range payload {
			payload[i] ^= mask[i%4]
		}
	}
	return opcode, payload, nil
}

func headerToken(header http.Header, name, token string) bool {
	for _, value := range header.Values(name) {
		for _, part := range strings.Split(value, ",") {
			if strings.EqualFold(strings.TrimSpace(part), token) {
				return true
			}
		}
	}
	return false
}
