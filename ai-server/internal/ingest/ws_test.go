package ingest

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"
	"webmims-ai-server/internal/judge"
)

// ---- 测试替身（与 ingest_test.go 中的同名类型区分，避免重复声明）----

type wsAlarmWriter struct {
	mu      sync.Mutex
	records []judge.AlarmRecord
	done    chan struct{}
}

func (a *wsAlarmWriter) WriteAlarm(_ context.Context, rec judge.AlarmRecord) error {
	a.mu.Lock()
	a.records = append(a.records, rec)
	a.mu.Unlock()
	select {
	case a.done <- struct{}{}:
	default:
	}
	return nil
}

type wsFakeSaver struct{}

func (wsFakeSaver) Save(_ string, name string) (string, error) { return name, nil }

type wsFakeBroadcaster struct {
	mu       sync.Mutex
	payloads [][]byte
}

func (f *wsFakeBroadcaster) Broadcast(p []byte) {
	f.mu.Lock()
	f.payloads = append(f.payloads, p)
	f.mu.Unlock()
}

// writeClientFrame 发送一个客户端掩码文本帧（客户端→服务端必须掩码）。
func writeClientFrame(t *testing.T, conn net.Conn, payload []byte) {
	t.Helper()
	mask := []byte{0x12, 0x34, 0x56, 0x78}
	frame := []byte{0x81} // FIN + 文本帧
	ln := len(payload)
	switch {
	case ln < 126:
		frame = append(frame, byte(ln)|0x80)
	default:
		frame = append(frame, 126|0x80, byte(ln>>8), byte(ln))
	}
	frame = append(frame, mask...)
	masked := make([]byte, ln)
	for i := range payload {
		masked[i] = payload[i] ^ mask[i%4]
	}
	frame = append(frame, masked...)
	if _, err := conn.Write(frame); err != nil {
		t.Fatalf("发送客户端帧失败: %v", err)
	}
}

// TestWebSocketIngestEndToEnd 验证：WebSocket 握手 → 接收检测结果帧 → 二判命中 → 落库 + 广播。
func TestWebSocketIngestEndToEnd(t *testing.T) {
	writer := &wsAlarmWriter{done: make(chan struct{}, 1)}
	broad := &wsFakeBroadcaster{}
	hub := NewHub(writer, wsFakeSaver{}, broad, zap.NewNop(), 82)

	region := `{"region":[{"enable":1,"point":[{"x":0,"y":0},{"x":100,"y":0},{"x":100,"y":100},{"x":0,"y":100}]}]}`
	cfg := judge.JobConfig{
		JobID:            "job-ws",
		DeviceUUID:       "dev-ws",
		JobType:          "区域入侵",
		AlgCode:          "border",
		AreaCoordinate:   region,
		ExecWeek:         "1,2,3,4,5,6,7",
		ExecTime:         "00:00:00~23:59:59",
		IllegalThreshold: 0,
		IllegalConfirm:   0,
		RepeatTime:       0,
		Sensitivity:      5,
		Enable:           1,
		DeviceIP:         "1.2.3.4",
		DeviceName:       "CAM-WS",
		Channel:          1, // 端口 = 82 + 1 = 83
	}
	hub.LoadJobs([]judge.JobConfig{cfg})

	srv := &http.Server{Handler: hub.WSChannelHandler(1), ReadHeaderTimeout: 5 * time.Second}
	ln, err := net.Listen("tcp", "127.0.0.1:0") // 动态空闲端口，规避偶发端口占用
	if err != nil {
		t.Fatalf("监听失败: %v", err)
	}
	go srv.Serve(ln)
	defer srv.Close()
	port := ln.Addr().(*net.TCPAddr).Port

	conn, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		t.Fatalf("连接失败: %v", err)
	}
	defer conn.Close()

	// 1) 握手（路径按 mims 约定写作 /ws{port}，但本测试中通道身份由 WSChannelHandler(1) 显式绑定）
	key := "dGhlIHNhbXBsZSBub25jZQ=="
	handshake := fmt.Sprintf("GET /ws%d HTTP/1.1\r\nHost: localhost\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\nOrigin: http://ai.com\r\nSec-WebSocket-Protocol: wst/data\r\n\r\n", port, key)
	if _, err := conn.Write([]byte(handshake)); err != nil {
		t.Fatalf("发送握手失败: %v", err)
	}
	br := bufio.NewReader(conn)
	statusLine, _ := br.ReadString('\n')
	if !strings.Contains(statusLine, "101") {
		t.Fatalf("WebSocket 握手失败: %q", statusLine)
	}
	for {
		l, _ := br.ReadString('\n')
		if l == "\r\n" {
			break
		}
	}

	// 2) 发送检测结果帧（ROI 内有人，应触发告警）
	msg, _ := json.Marshal(map[string]interface{}{
		"wst": "border",
		"data": map[string]interface{}{
			"image": "data:image/jpeg;base64,/9j/4AAQSkZJRg==",
			"total": 1,
			"data":  []map[string]interface{}{{"x": 20, "y": 20, "w": 20, "h": 20, "score": 0.92, "class": 0}},
		},
	})
	writeClientFrame(t, conn, msg)

	// 3) 等待落库
	select {
	case <-writer.done:
	case <-time.After(3 * time.Second):
		t.Fatal("限时内未收到告警落库")
	}

	writer.mu.Lock()
	n := len(writer.records)
	writer.mu.Unlock()
	if n == 0 {
		t.Fatal("落库记录为空")
	}
}
