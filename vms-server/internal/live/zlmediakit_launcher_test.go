package live

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestZLMediaKitLauncherStartAndStop(t *testing.T) {
	var started, stopped bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	if err := process.Stop(); err != nil {
		t.Fatal(err)
	}
	if !started || !stopped {
		t.Fatalf("incomplete controller lifecycle start=%v stop=%v", started, stopped)
	}
}
