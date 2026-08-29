package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"go.uber.org/zap"
	"webmims-vms/internal/config"
	"webmims-vms/internal/live"
)

// routerResolver 为HTTP测试返回固定视频源。
type routerResolver struct{}

// Resolve 返回固定测试地址。
func (routerResolver) Resolve(context.Context, live.LiveRequest) (string, error) {
	return "rtsp://camera/sub", nil
}

// ResolveAnalysis 返回HTTP测试模型路径。
func (routerResolver) ResolveAnalysis(context.Context, string) (string, error) {
	return "/models/test.cfg", nil
}

// routerProcess 是HTTP测试使用的可停止进程。
type routerProcess struct {
	done chan error
	once sync.Once
}

// Stop 结束测试任务。
func (p *routerProcess) Stop() error {
	p.once.Do(func() { close(p.done) })
	return nil
}

// Done 返回退出通知。
func (p *routerProcess) Done() <-chan error { return p.done }

// routerLauncher 不执行外部程序。
type routerLauncher struct{}

// Start 返回测试进程。
func (routerLauncher) Start(live.StartSpec) (live.Process, error) {
	return &routerProcess{done: make(chan error)}, nil
}

// TestRouterAuthAndLive 验证原apiKey头、参数错误和成功响应格式。
func TestRouterAuthAndLive(t *testing.T) {
	cfg := config.Config{PaaS: config.PaaSConfig{Push: "127.0.0.1:10000", PushLAN: "127.0.0.1:10000", Pull: "https://public:28088", PullLAN: "https://lan:28088"}}
	service := live.NewService(cfg, routerResolver{}, routerLauncher{}, zap.NewNop())
	router := NewRouter(live.NewHandler(service, zap.NewNop()), service, zap.NewNop(), true)

	unauthorized := httptest.NewRecorder()
	router.ServeHTTP(unauthorized, httptest.NewRequest(http.MethodPost, "/vms/live", strings.NewReader(`{}`)))
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", unauthorized.Code)
	}

	invalid := httptest.NewRecorder()
	invalidRequest := httptest.NewRequest(http.MethodPost, "/vms/live", strings.NewReader(`{}`))
	invalidRequest.Header.Set("Content-Type", "application/json")
	invalidRequest.Header.Set("X-Subject-Saas", "webMims")
	router.ServeHTTP(invalid, invalidRequest)
	if invalid.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", invalid.Code, invalid.Body.String())
	}

	success := httptest.NewRecorder()
	successRequest := httptest.NewRequest(http.MethodPost, "/vms/live", strings.NewReader(`{"deviceId":"device-1","uuid":"uuid-1","channelId":1,"subType":"sub","pushModel":"lan"}`))
	successRequest.Header.Set("Content-Type", "application/json")
	successRequest.Header.Set("X-Subject-Saas", "webMims")
	router.ServeHTTP(success, successRequest)
	if success.Code != http.StatusOK || !strings.Contains(success.Body.String(), `"httpFlv":"https://lan:28088/live/sub-lan--uuid-1.flv"`) {
		t.Fatalf("unexpected success: status=%d body=%s", success.Code, success.Body.String())
	}
	service.StopAll()
}

// TestRouterVideo 验证真实/vms/video路由和原VMS层url字段。
func TestRouterVideo(t *testing.T) {
	cfg := config.Config{PaaS: config.PaaSConfig{Push: "127.0.0.1:10000", PushLAN: "127.0.0.1:10000", Pull: "https://public:28088", PullLAN: "https://lan:28088"}}
	service := live.NewService(cfg, routerResolver{}, routerLauncher{}, zap.NewNop())
	router := NewRouter(live.NewHandler(service, zap.NewNop()), service, zap.NewNop(), false)

	request := httptest.NewRequest(http.MethodPost, "/vms/video", strings.NewReader(`{"uuid":"camera-1","ip":"192.168.100.112","port":554,"userName":"admin","password":"secret","manufacturer":"hk","deviceType":"ipc","channelId":1,"subType":"sub","pushModel":"lan"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"url":"rtmp://127.0.0.1:10000/live/sub-lan--camera-1"`) {
		t.Fatalf("unexpected video response: status=%d body=%s", response.Code, response.Body.String())
	}
	if strings.Contains(response.Body.String(), "inputRtspUrl") || strings.Contains(response.Body.String(), "outputRtspUrl") {
		t.Fatalf("ordinary video response must keep the existing three-field contract: %s", response.Body.String())
	}
	service.StopAll()
}
