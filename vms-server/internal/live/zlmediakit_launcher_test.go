package live

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestZLMediaKitLauncherStartAndStop(t *testing.T) {
	var started, stopped bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/stat/livestat" {
			if r.URL.Query().Get("room") != "live/sub-lan--camera-1" {
				t.Fatalf("unexpected status room: %q", r.URL.Query().Get("room"))
			}
			_, _ = w.Write([]byte(`{"publishers":[{"key":"live/sub-lan--camera-1"}],"players":[]}`))
			return
		}
		var request struct {
			App  string `json:"app"`
			Name string `json:"name"`
			URL  string `json:"url"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatal(err)
		}
		if request.App != "live" || request.Name != "sub-lan--camera-1" {
			t.Fatalf("unexpected control request: %#v", request)
		}
		if r.Method == http.MethodPost {
			started = true
			if request.URL != "rtsp://user:password@camera/live" {
				t.Fatalf("source was changed: %q", request.URL)
			}
			_, _ = w.Write([]byte(`{"status":"started","key":"key","inputRtspUrl":"rtsp://media:8554/live/sub-lan--camera-1","rtmpUrl":"rtmp://media:10000/live/sub-lan--camera-1"}`))
			return
		}
		stopped = true
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	launcher := NewZLMediaKitLauncher(server.URL, time.Second)
	process, err := launcher.Start(StartSpec{StreamName: "sub-lan--camera-1", SourceURL: "rtsp://user:password@camera/live", AIModel: "/models/helmet.cfg"})
	if err != nil {
		t.Fatal(err)
	}
	input, output := process.(MediaURLProvider).MediaURLs()
	if input != "rtsp://media:8554/live/sub-lan--camera-1" || output != "rtsp://media:8554/live/ai-sub-lan--camera-1" {
		t.Fatalf("unexpected AI URLs input=%q output=%q", input, output)
	}
	alive, err := process.(HealthProcess).Alive(context.Background())
	if err != nil || !alive {
		t.Fatalf("publisher health alive=%v err=%v", alive, err)
	}
	if err := process.Stop(); err != nil {
		t.Fatal(err)
	}
	if !started || !stopped {
		t.Fatalf("incomplete controller lifecycle start=%v stop=%v", started, stopped)
	}
}
