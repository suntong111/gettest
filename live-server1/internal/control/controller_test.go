package control

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"webmims-live-zlm/internal/config"
	"webmims-live-zlm/internal/zlm"
)

// TestOpenRebuildsOnlyMissingStream 验证一路 publisher 消失时只重建该路，不触碰其他正常流。
func TestOpenRebuildsOnlyMissingStream(t *testing.T) {
	secretFile := filepath.Join(t.TempDir(), "api.secret")
	if err := os.WriteFile(secretFile, []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	media := map[string]bool{}
	adds := map[string]int{}
	deletes := map[string]int{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
			return
		}
		stream := r.Form.Get("stream")
		mu.Lock()
		defer mu.Unlock()
		switch r.URL.Path {
		case "/index/api/addStreamProxy":
			adds[stream]++
			media[stream] = true
			_, _ = fmt.Fprintf(w, `{"code":0,"data":{"key":"proxy-%s-%d"}}`, stream, adds[stream])
		case "/index/api/getMediaList":
			if media[stream] {
				_, _ = fmt.Fprintf(w, `{"code":0,"data":[{"schema":"rtsp","vhost":"__defaultVhost__","app":"live","stream":"%s","tracks":[{"codec_type":0,"codec_type_name":"video"}]}]}`, stream)
			} else {
				_, _ = fmt.Fprint(w, `{"code":0,"data":[]}`)
			}
		case "/index/api/delStreamProxy":
			key := r.Form.Get("key")
			for name := range media {
				if strings.Contains(key, name) {
					deletes[name]++
					media[name] = false
				}
			}
			_, _ = fmt.Fprint(w, `{"code":0,"data":{"flag":true}}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	cfg := config.Config{ZLMediaKit: config.ZLMediaKitConfig{
		APIBase: server.URL, SecretFile: secretFile, VHost: "__defaultVhost__", App: "live",
		RTSPPublicBase: "rtsp://media:8554", RTMPPublicBase: "rtmp://media:11935",
		RequestTimeout: "1s", ReadyTimeout: "1s", RetryCount: -1,
	}}
	client, err := zlm.New(cfg.ZLMediaKit)
	if err != nil {
		t.Fatal(err)
	}
	controller := New(cfg, client)
	ctx := context.Background()
	if _, err := controller.Open(ctx, "live", "camera-1", "rtsp://user:password@camera-1/live"); err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Open(ctx, "live", "camera-2", "rtsp://user:password@camera-2/live"); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	media["camera-1"] = false
	mu.Unlock()
	result, err := controller.Open(ctx, "live", "camera-1", "rtsp://user:password@camera-1/live")
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "restarted" {
		t.Fatalf("missing stream status = %q, want restarted", result.Status)
	}
	mu.Lock()
	defer mu.Unlock()
	if adds["camera-1"] != 2 || deletes["camera-1"] != 1 {
		t.Fatalf("camera-1 lifecycle adds=%d deletes=%d", adds["camera-1"], deletes["camera-1"])
	}
	if adds["camera-2"] != 1 || deletes["camera-2"] != 0 || !media["camera-2"] {
		t.Fatalf("healthy camera-2 was affected: adds=%d deletes=%d ready=%v", adds["camera-2"], deletes["camera-2"], media["camera-2"])
	}
}
