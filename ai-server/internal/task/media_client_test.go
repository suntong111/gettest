package task

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestMediaClientOpenAndClose 验证ai-server严格调用live-server1已存在的控制协议。
func TestMediaClientOpenAndClose(t *testing.T) {
	var opened, closed bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/control/pull" {
			t.Fatalf("错误路径: %s", r.URL.Path)
		}
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["app"] != "live" || body["name"] != "ai-job-1" {
			t.Fatalf("错误控制参数: %+v", body)
		}
		if r.Method == http.MethodPost {
			opened = true
			_ = json.NewEncoder(w).Encode(map[string]string{"status": "started", "rtmpUrl": "rtmp://media/live/ai-job-1"})
			return
		}
		if r.Method == http.MethodDelete {
			closed = true
			_ = json.NewEncoder(w).Encode(map[string]string{"status": "stopped"})
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	}))
	defer server.Close()
	client := NewMediaClient(time.Second, server.URL, "https://media", "https://media")
	result, err := client.OpenBoard(t.Context(), "ai-job-1", "rtsp://board/live/result")
	if err != nil {
		t.Fatal(err)
	}
	if !opened || result.HTTPFLV != "https://media/live/ai-job-1.flv" {
		t.Fatalf("拉流结果错误: %+v", result)
	}
	if err := client.CloseBoard(t.Context(), "ai-job-1"); err != nil {
		t.Fatal(err)
	}
	if !closed {
		t.Fatal("未调用单流停止接口")
	}
}

// TestMediaClientCloseMissingStreamIsIdempotent 固定live-server1已证实的行为：
// 停止一条不存在的流会返回404，停止本就不存在的流应视为成功，
// 否则启动失败后的清理与重复停止都会失败。
func TestMediaClientCloseMissingStreamIsIdempotent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		http.Error(w, "session not found", http.StatusNotFound)
	}))
	defer server.Close()
	client := NewMediaClient(time.Second, server.URL, "https://media", "https://media")
	if err := client.CloseBoard(t.Context(), "ai-job-1"); err != nil {
		t.Fatalf("停止不存在的流应视为幂等成功，实际: %v", err)
	}
}
