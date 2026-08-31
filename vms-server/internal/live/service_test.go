package live

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"

	"go.uber.org/zap"
	"webmims-vms/internal/config"
)

// staticResolver 为测试返回固定真实源，不依赖现场摄像机。
type staticResolver struct {
	source string
	models map[string]string
}

// Resolve 返回测试源地址。
func (r staticResolver) Resolve(context.Context, LiveRequest) (string, error) {
	if r.source == "" {
		return "", ErrSourceNotFound
	}
	return r.source, nil
}

// ResolveAnalysis 返回测试配置中登记的模型路径。
func (r staticResolver) ResolveAnalysis(_ context.Context, name string) (string, error) {
	model := r.models[name]
	if model == "" {
		return "", ErrAnalysisNotFound
	}
	return model, nil
}

// fakeLauncher 记录启动参数，验证业务层无需连接真实媒体服务。
type fakeLauncher struct {
	mu        sync.Mutex
	specs     []StartSpec
	processes []*fakeProcess
}

// Start 创建可由DELETE停止的测试进程。
func (l *fakeLauncher) Start(spec StartSpec) (Process, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	process := &fakeProcess{done: make(chan error, 1), alive: true}
	l.specs = append(l.specs, spec)
	l.processes = append(l.processes, process)
	return process, nil
}

// fakeProcess 模拟长时间运行的媒体会话。
type fakeProcess struct {
	done chan error
	once sync.Once
	mu   sync.Mutex
	alive bool
}

// Stop 结束模拟进程。
func (p *fakeProcess) Stop() error {
	p.once.Do(func() {
		p.mu.Lock()
		p.alive = false
		p.mu.Unlock()
		p.done <- nil
		close(p.done)
	})
	return nil
}

// Done 返回模拟退出通知。
func (p *fakeProcess) Done() <-chan error { return p.done }

func (p *fakeProcess) Alive(context.Context) (bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.alive, nil
}

// testConfig 创建不依赖文件的媒体地址配置。
func testConfig() config.Config {
	return config.Config{PaaS: config.PaaSConfig{Push: "10.0.0.1:10000", PushLAN: "127.0.0.1:10000", Pull: "https://public.example:28088", PullLAN: "https://lan.example:28088"}}
}

// TestOpenLiveAndClose 验证原流名、三个播放地址、幂等打开和关闭生命周期。
func TestOpenLiveAndClose(t *testing.T) {
	launcher := &fakeLauncher{}
	service := NewService(testConfig(), staticResolver{source: "rtsp://camera/main"}, launcher, zap.NewNop())
	request := LiveRequest{DeviceID: "device-60", UUID: "86afd7a1-419d-492b-a80c-0b30c8d", ChannelID: 1, SubType: "sub", PushModel: "lan"}
	response, err := service.OpenLive(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	expectedRTMP := "rtmp://127.0.0.1:10000/live/sub-lan--86afd7a1-419d-492b-a80c-0b30c8d"
	if response.URL != expectedRTMP || response.HTTPFLV != "https://lan.example:28088/live/sub-lan--86afd7a1-419d-492b-a80c-0b30c8d.flv" || response.HLS != "https://lan.example:28088/live/sub-lan--86afd7a1-419d-492b-a80c-0b30c8d.m3u8" {
		t.Fatalf("unexpected response: %#v", response)
	}
	if _, err := service.OpenLive(context.Background(), request); err != nil {
		t.Fatal(err)
	}
	if len(launcher.specs) != 1 || launcher.specs[0].StreamName != request.StreamName() {
		t.Fatalf("idempotent open must start one process: %#v", launcher.specs)
	}
	if err := service.CloseLive(request); err != nil {
		t.Fatal(err)
	}
	if err := service.CloseLive(request); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("second close should report missing session: %v", err)
	}
}

// TestStaleSessionRebuiltOnlyForCurrentStream 验证 VMS 不返回失效缓存且不会重启其他摄像机会话。
func TestStaleSessionRebuiltOnlyForCurrentStream(t *testing.T) {
	launcher := &fakeLauncher{}
	service := NewService(testConfig(), staticResolver{source: "rtsp://camera/main"}, launcher, zap.NewNop())
	first := LiveRequest{DeviceID: "device-1", UUID: "camera-1", ChannelID: 1, SubType: "sub", PushModel: "lan"}
	second := LiveRequest{DeviceID: "device-2", UUID: "camera-2", ChannelID: 1, SubType: "sub", PushModel: "lan"}
	if _, err := service.OpenLive(context.Background(), first); err != nil {
		t.Fatal(err)
	}
	if _, err := service.OpenLive(context.Background(), second); err != nil {
		t.Fatal(err)
	}
	launcher.processes[0].mu.Lock()
	launcher.processes[0].alive = false
	launcher.processes[0].mu.Unlock()
	if _, err := service.OpenLive(context.Background(), first); err != nil {
		t.Fatal(err)
	}
	if len(launcher.specs) != 3 || launcher.specs[2].StreamName != first.StreamName() {
		t.Fatalf("only stale camera should restart: %#v", launcher.specs)
	}
	alive, _ := launcher.processes[1].Alive(context.Background())
	if !alive {
		t.Fatal("healthy camera-2 process was stopped")
	}
}

// TestOpenVideo 验证当前原VMS直连字段、海康RTSP规则和url响应字段。
func TestOpenVideo(t *testing.T) {
	launcher := &fakeLauncher{}
	resolver, err := NewFileResolver("../../config/devices.json", false)
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(testConfig(), resolver, launcher, zap.NewNop())
	request := LiveRequest{UUID: "camera-1", IP: "192.168.100.112", Port: 80, UserName: "admin", Password: "secret", Manufacturer: "hk", DeviceType: "ipc", ChannelID: 1, SubType: "sub", PushModel: "lan"}
	response, err := service.OpenVideo(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if response.URL != "rtmp://127.0.0.1:10000/live/sub-lan--camera-1" {
		t.Fatalf("unexpected url response: %#v", response)
	}
	if len(launcher.specs) != 1 || launcher.specs[0].SourceURL != "rtsp://admin:secret@192.168.100.112:554/Streaming/Channels/102?transportmode=unicast" {
		t.Fatalf("unexpected hikvision source: %#v", launcher.specs)
	}
	service.StopAll()
}

// TestOpenVideoRejectsIncompleteRequest 验证空连接参数不会返回伪造播放地址。
func TestOpenVideoRejectsIncompleteRequest(t *testing.T) {
	service := NewService(testConfig(), staticResolver{source: "rtsp://camera/sub"}, &fakeLauncher{}, zap.NewNop())
	if _, err := service.OpenVideo(context.Background(), LiveRequest{}); !errors.Is(err, ErrInvalidParameter) {
		t.Fatalf("expected invalid parameter, got %v", err)
	}
}

// TestOpenAnalysis 验证分析模型被传入独立媒体会话而不是伪造成功。
func TestOpenAnalysis(t *testing.T) {
	launcher := &fakeLauncher{}
	service := NewService(testConfig(), staticResolver{source: "rtsp://camera/sub", models: map[string]string{"helmet": "/models/helmet.cfg"}}, launcher, zap.NewNop())
	request := AnalysisRequest{LiveRequest: LiveRequest{DeviceID: "device-1", ChannelID: 2, SubType: "sub", PushModel: "wan"}, Analysis: "helmet"}
	if _, err := service.OpenAnalysis(context.Background(), request); err != nil {
		t.Fatal(err)
	}
	if len(launcher.specs) != 1 || launcher.specs[0].AIModel != "/models/helmet.cfg" || launcher.specs[0].Identity != "device-1" {
		t.Fatalf("analysis spec mismatch: %#v", launcher.specs)
	}
	service.StopAll()
}

// TestIdentifierAndLegacySubtype 验证旧Swagger数字字段和当前字符串字段兼容。
func TestIdentifierAndLegacySubtype(t *testing.T) {
	var request LiveRequest
	if err := json.Unmarshal([]byte(`{"deviceId":60,"channelId":1,"subtype":1}`), &request); err != nil {
		t.Fatal(err)
	}
	if err := request.Normalize(); err != nil {
		t.Fatal(err)
	}
	if request.DeviceID != "60" || request.SubType != "sub" || request.PushModel != "lan" {
		t.Fatalf("legacy request mismatch: %#v", request)
	}
}
