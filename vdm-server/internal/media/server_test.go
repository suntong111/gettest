package media

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestRegistryServesProducedFLV 验证播放接口产生的字节会原样交给 HTTP-FLV 客户端。
func TestRegistryServesProducedFLV(t *testing.T) {
	registry := NewRegistry()
	stream := registry.Create("history")
	data := []byte{'F', 'L', 'V', 1, 5}
	if _, err := stream.Write(data); err != nil {
		t.Fatal(err)
	}
	stream.CloseWithError(nil)
	response := httptest.NewRecorder()
	registry.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/live/history.flv", nil))
	if response.Code != http.StatusOK || response.Body.String() != string(data) {
		t.Fatalf("status=%d body=%v", response.Code, response.Body.Bytes())
	}
}
