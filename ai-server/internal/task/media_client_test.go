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
