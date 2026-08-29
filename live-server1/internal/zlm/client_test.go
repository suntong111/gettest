package zlm

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"webmims-live-zlm/internal/config"
)

func TestPullLifecycleUsesLockedAPIContract(t *testing.T) {
	secret := "test-secret"
	secretFile := filepath.Join(t.TempDir(), "api.secret")
	if err := os.WriteFile(secretFile, []byte(secret), 0o600); err != nil {
		t.Fatal(err)
	}
	var addSeen, deleteSeen bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		if r.Form.Get("secret") != secret {
			t.Fatalf("secret missing from ZLM request")
		}
		switch r.URL.Path {
		case "/index/api/addStreamProxy":
			addSeen = true
			if r.Form.Get("url") != "rtsp://user:password@camera/live" || r.Form.Get("rtp_type") != "0" || r.Form.Get("enable_rtsp") != "1" {
				t.Fatalf("unexpected add form: %#v", r.Form)
			}
			_, _ = fmt.Fprint(w, `{"code":0,"data":{"key":"__defaultVhost__/live/camera-1"}}`)
		case "/index/api/getMediaList":
			_, _ = fmt.Fprint(w, `{"code":0,"data":[{"schema":"rtsp","vhost":"__defaultVhost__","app":"live","stream":"camera-1","tracks":[{"codec_type":0,"codec_type_name":"video"}]}]}`)
		case "/index/api/delStreamProxy":
			deleteSeen = true
			_, _ = fmt.Fprint(w, `{"code":0,"data":{"flag":true}}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client, err := New(config.ZLMediaKitConfig{APIBase: server.URL, SecretFile: secretFile, VHost: "__defaultVhost__", App: "live", RequestTimeout: "1s", ReadyTimeout: "1s"})
	if err != nil {
		t.Fatal(err)
	}
	proxy, err := client.AddPull(context.Background(), "camera-1", "rtsp://user:password@camera/live")
	if err != nil {
		t.Fatal(err)
	}
	if err := client.WaitReady(context.Background(), proxy); err != nil {
		t.Fatal(err)
	}
	if err := client.DeletePull(context.Background(), proxy.Key); err != nil {
		t.Fatal(err)
	}
	if !addSeen || !deleteSeen {
		t.Fatalf("incomplete lifecycle add=%v delete=%v", addSeen, deleteSeen)
	}
}

func TestAPIErrorDoesNotExposeUpstreamMessage(t *testing.T) {
	secretFile := filepath.Join(t.TempDir(), "api.secret")
	_ = os.WriteFile(secretFile, []byte("secret"), 0o600)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, `{"code":-1,"msg":"rtsp://user:password@camera/private failed"}`)
	}))
	defer server.Close()
	client, _ := New(config.ZLMediaKitConfig{APIBase: server.URL, SecretFile: secretFile, VHost: "__defaultVhost__", App: "live", RequestTimeout: "1s", ReadyTimeout: "1s"})
	_, err := client.AddPull(context.Background(), "camera-1", "rtsp://user:password@camera/live")
	if err == nil || err.Error() == "" || err.Error() == "rtsp://user:password@camera/private failed" {
		t.Fatalf("unexpected sanitized error: %v", err)
	}
}
