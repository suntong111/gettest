package ingest

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"go.uber.org/zap"
	"webmims-ai-server/internal/judge"
)

// wsGUID 是 RFC 6455 规定的 WebSocket 握手魔法字符串。
const wsGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

// WSChannelHandler 返回按通道号绑定设备身份的 WebSocket 接入处理器。
// 与 mims 一致：每个通道监听独立端口 wsBasePort+channelNum，连接本身即确定设备身份，
// 算法程序推送的 WsMsg{Wst, Data:{image,total,data:[boxes]}} 经此接入二判流程。
// 该实现仅使用 Go 标准库，无需引入 gorilla/websocket 等第三方依赖（离线可编译）。
func (h *Hub) WSChannelHandler(channel int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, brw, err := upgradeWebSocket(w, r)
		if err != nil {
			// upgradeWebSocket 已在握手失败时写入响应
			h.log.Warn("WebSocket 握手失败", zap.Int("channel", channel), zap.Error(err))
			return
		}
		defer conn.Close()
		h.serveWebSocket(conn, brw, channel)
	}
}

// upgradeWebSocket 校验并响应 WebSocket 握手，成功后返回已接管的连接。
// 握手前的错误通过 http.Error 返回；握手（Hijack）后的错误直接关闭连接。
func upgradeWebSocket(w http.ResponseWriter, r *http.Request) (net.Conn, *bufio.ReadWriter, error) {
	hj, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "response writer 不支持 Hijack", http.StatusInternalServerError)
		return nil, nil, fmt.Errorf("响应写入器不支持 Hijack")
	}
	if !strings.Contains(strings.ToLower(r.Header.Get("Connection")), "upgrade") ||
		strings.ToLower(r.Header.Get("Upgrade")) != "websocket" {
		http.Error(w, "非 WebSocket 升级请求", http.StatusBadRequest)
		return nil, nil, fmt.Errorf("非 WebSocket 升级请求")
	}
	key := r.Header.Get("Sec-WebSocket-Key")
	if key == "" {
		http.Error(w, "缺少 Sec-WebSocket-Key", http.StatusBadRequest)
		return nil, nil, fmt.Errorf("缺少 Sec-WebSocket-Key")
	}
	if r.Header.Get("Sec-WebSocket-Version") != "13" {
		http.Error(w, "仅支持 WebSocket 13 版本", http.StatusBadRequest)
		return nil, nil, fmt.Errorf("仅支持 WebSocket 13 版本")
	}
	conn, brw, err := hj.Hijack()
	if err != nil {
		return nil, nil, fmt.Errorf("Hijack 失败: %w", err)
	}
	var sb strings.Builder
	sb.WriteString("HTTP/1.1 101 Switching Protocols\r\n")
	sb.WriteString("Upgrade: websocket\r\n")
	sb.WriteString("Connection: Upgrade\r\n")
	sb.WriteString("Sec-WebSocket-Accept: " + computeAccept(key) + "\r\n")
	if proto := r.Header.Get("Sec-WebSocket-Protocol"); proto != "" {
		// 回显客户端声明的子协议（mims 使用 wst/data）
		sb.WriteString("Sec-WebSocket-Protocol: " + proto + "\r\n")
	}
	sb.WriteString("\r\n")
	if _, err := brw.WriteString(sb.String()); err != nil {
		conn.Close()
		return nil, nil, fmt.Errorf("写握手响应失败: %w", err)
	}
	if err := brw.Flush(); err != nil {
		conn.Close()
		return nil, nil, fmt.Errorf("刷新握手响应失败: %w", err)
	}
	return conn, brw, nil
}

// computeAccept 计算 RFC 6455 的 Sec-WebSocket-Accept。
func computeAccept(key string) string {
	h := sha1.New()
	h.Write([]byte(key + wsGUID))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

// serveWebSocket 读取并分发 WebSocket 帧，直到连接关闭或收到 Close 帧。
func (h *Hub) serveWebSocket(conn net.Conn, brw *bufio.ReadWriter, channel int) {
	defer conn.Close()
	var fragBuf []byte
	var fragOp int
	for {
		fin, opcode, payload, err := readWSFrame(brw)
		if err != nil {
			if err != io.EOF {
				h.log.Warn("读取 WebSocket 帧失败", zap.Error(err))
			}
			return
		}
		switch opcode {
		case 0x0: // 分片续帧
			fragBuf = append(fragBuf, payload...)
			if fin {
				if fragOp == 0x1 {
					h.handleWSMessage(fragBuf, channel)
				}
				fragBuf = nil
				fragOp = 0
			}
		case 0x1: // 文本帧（检测结果 JSON）
			if fin {
				h.handleWSMessage(payload, channel)
			} else {
				fragOp = opcode
				fragBuf = append([]byte(nil), payload...)
			}
		case 0x2: // 二进制帧（本服务不使用）
			if !fin {
				fragOp = opcode
				fragBuf = append([]byte(nil), payload...)
			}
		case 0x8: // Close
			return
		case 0x9: // Ping -> 回 Pong
			_ = writeWSFrame(brw, 0xA, nil)
		case 0xA: // Pong，忽略
		}
	}
}

// handleWSMessage 解析 WsMsg 并接入二判流程。
// 若 WS 通道已绑定设备身份，则用其补全 deviceUuid/jobId（与 mims 一致：
// WS 连接本身按通道绑定设备）；消息体携带的 deviceUuid/jobId 可覆盖该默认值。
func (h *Hub) handleWSMessage(payload []byte, channel int) {
	var wire struct {
		Wst  string `json:"wst"`
		Data struct {
			Image string               `json:"image"`
			Total int                  `json:"total"`
			Data  []judge.DetectionBox `json:"data"`
		} `json:"data"`
		DeviceUUID string `json:"deviceUuid"`
		JobID      string `json:"jobId"`
	}
	if err := json.Unmarshal(payload, &wire); err != nil {
		h.log.Warn("解析 WebSocket 检测结果失败", zap.Error(err))
		return
	}
	frame := judge.DetectionFrame{
		DeviceUUID: wire.DeviceUUID,
		JobID:      wire.JobID,
		Wst:        wire.Wst,
		Image:      wire.Data.Image,
		Boxes:      wire.Data.Data,
		ReceivedAt: time.Now(),
	}
	if job := h.resolveByChannel(channel); job != nil {
		cfg := job.Config()
		if frame.DeviceUUID == "" {
			frame.DeviceUUID = cfg.DeviceUUID
		}
		if frame.JobID == "" {
			frame.JobID = cfg.JobID
		}
	}
	if matched, res, err := h.Ingest(frame); err != nil {
		h.log.Warn("WebSocket 二判失败", zap.Error(err))
	} else if !matched {
		h.log.Debug("WebSocket 检测结果无匹配任务",
			zap.String("device", frame.DeviceUUID), zap.String("wst", frame.Wst))
		_ = res
	}
}

// readWSFrame 读取一个 WebSocket 数据帧（处理掩码与 7/16/64 位长度），返回 fin 标志、opcode 与载荷。
func readWSFrame(brw *bufio.ReadWriter) (fin bool, opcode int, payload []byte, err error) {
	hdr := make([]byte, 2)
	if _, err = io.ReadFull(brw, hdr); err != nil {
		return
	}
	fin = hdr[0]&0x80 != 0
	opcode = int(hdr[0] & 0x0f)
	masked := hdr[1]&0x80 != 0
	length := int(hdr[1] & 0x7f)
	switch length {
	case 126:
		ext := make([]byte, 2)
		if _, err = io.ReadFull(brw, ext); err != nil {
			return
		}
		length = int(ext[0])<<8 | int(ext[1])
	case 127:
		ext := make([]byte, 8)
		if _, err = io.ReadFull(brw, ext); err != nil {
			return
		}
		length = int(ext[0])<<56 | int(ext[1])<<48 | int(ext[2])<<40 | int(ext[3])<<32 |
			int(ext[4])<<24 | int(ext[5])<<16 | int(ext[6])<<8 | int(ext[7])
	}
	var maskKey []byte
	if masked {
		maskKey = make([]byte, 4)
		if _, err = io.ReadFull(brw, maskKey); err != nil {
			return
		}
	}
	payload = make([]byte, length)
	if _, err = io.ReadFull(brw, payload); err != nil {
		return
	}
	if masked {
		for i := range payload {
			payload[i] ^= maskKey[i%4]
		}
	}
	return
}

// writeWSFrame 发送一个服务端到客户端的 WebSocket 帧（服务端发送无需掩码）。
func writeWSFrame(brw *bufio.ReadWriter, opcode int, payload []byte) error {
	length := len(payload)
	_ = brw.WriteByte(0x80 | byte(opcode))
	switch {
	case length < 126:
		_ = brw.WriteByte(byte(length))
	case length < 65536:
		_ = brw.WriteByte(126)
		_ = brw.WriteByte(byte(length >> 8))
		_ = brw.WriteByte(byte(length))
	default:
		_ = brw.WriteByte(127)
		b := make([]byte, 8)
		for i := 0; i < 8; i++ {
			b[7-i] = byte(length >> (8 * i))
		}
		_, _ = brw.Write(b)
	}
	if length > 0 {
		_, _ = brw.Write(payload)
	}
	return brw.Flush()
}
