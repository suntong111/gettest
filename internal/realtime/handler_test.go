package realtime

import (
	"net/http/httptest"
	"testing"

	"golang.org/x/net/websocket"
)

// TestValidateOrigin 验证旧前端需要的本机/私网来源可连接，公网跨站来源被拒绝。
func TestValidateOrigin(t *testing.T) {
	tests := []struct {
		origin string
		host   string
		ok     bool
	}{
		{"http://localhost:8080", "192.168.1.186:8092", true},
		{"http://192.168.1.20:8080", "192.168.1.186:8092", true},
		{"https://monitor.example.com", "monitor.example.com", true},
		{"https://evil.example.net", "monitor.example.com", false},
	}
	for _, test := range tests {
		request := httptest.NewRequest("GET", "http://"+test.host+"/ws", nil)
		request.Host = test.host
		request.Header.Set("Origin", test.origin)
		err := validateOrigin(&websocket.Config{}, request)
		if (err == nil) != test.ok {
			t.Fatalf("origin=%s host=%s err=%v", test.origin, test.host, err)
		}
	}
}
