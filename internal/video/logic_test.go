package video

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"webmims-api/config"
)

// fakeDeviceFinder 返回测试设备，不连接真实数据库。
type fakeDeviceFinder struct {
	device Device
	err    error
}

// FindDevice 实现业务层设备查询接口。
func (f fakeDeviceFinder) FindDevice(context.Context, string) (Device, error) { return f.device, f.err }

// fakeVMSOpener 记录Gin实际交给VMS的字段。
type fakeVMSOpener struct {
	endpoint string
	request  VMSVideoRequest
	response VMSVideoResponse
	err      error
}

// Open 返回受控VMS测试响应。
func (f *fakeVMSOpener) Open(_ context.Context, endpoint string, request VMSVideoRequest) (VMSVideoResponse, error) {
	f.endpoint, f.request = endpoint, request
	return f.response, f.err
}

// TestPlayMapsIPCToVMS 验证原IPC零通道请求和VMS url到前端rtmp的转换。
func TestPlayMapsIPCToVMS(t *testing.T) {
	device := Device{UUID: "camera-1", IP: "192.168.100.120", Port: 554, UserName: "admin", Password: "secret", DeviceType: "ipc", Manufacturer: "hikvision", VMSURL: "127.0.0.1:6633", ChannelNum: 1}
	vms := &fakeVMSOpener{response: VMSVideoResponse{URL: "rtmp://media/live/sub-lan--camera-1", HTTPFLV: "https://media/live/sub-lan--camera-1.flv", HLS: "https://media/live/sub-lan--camera-1.m3u8"}}
	logic := NewLogic(fakeDeviceFinder{device: device}, vms)
	response, _, streamName, err := logic.Play(context.Background(), PlayRequest{Cmd: "play", SubType: "sub", PushModel: "lan", UUID: "camera-1"})
	if err != nil {
		t.Fatal(err)
	}
	if streamName != "sub-lan--camera-1" || response.RTMP != vms.response.URL || vms.endpoint != "127.0.0.1:6633" {
		t.Fatalf("unexpected play result: response=%#v endpoint=%q", response, vms.endpoint)
	}
	if vms.request.IP != device.IP || vms.request.Port != 554 || vms.request.ChannelID != 0 || vms.request.Manufacturer != "hk" || vms.request.DeviceType != "ipc" {
		t.Fatalf("unexpected vms request: %#v", vms.request)
	}
}

// TestPlayMapsNVRFields 验证NVR地址、密码和通道覆盖IPC字段。
func TestPlayMapsNVRFields(t *testing.T) {
	device := Device{UUID: "nvr-camera", IP: "camera", Port: 554, UserName: "admin", Password: "ipc-pass", DeviceType: "ipc", Manufacturer: "dh", VMSURL: "vms:6633", NVRIP: "192.168.1.10", NVRPassword: "nvr-pass", NVRChannel: 8}
	vms := &fakeVMSOpener{response: VMSVideoResponse{URL: "rtmp://x", HTTPFLV: "https://x.flv", HLS: "https://x.m3u8"}}
	logic := NewLogic(fakeDeviceFinder{device: device}, vms)
	if _, _, _, err := logic.Play(context.Background(), PlayRequest{Cmd: "play", SubType: "main", PushModel: "wan", UUID: device.UUID}); err != nil {
		t.Fatal(err)
	}
	if vms.request.IP != device.NVRIP || vms.request.Password != device.NVRPassword || vms.request.ChannelID != 8 || vms.request.DeviceType != "nvr" {
		t.Fatalf("unexpected nvr request: %#v", vms.request)
	}
}

// TestPlayRejectsInvalidOrIncompleteData 验证错误请求和缺失硬件字段不会调用VMS。
func TestPlayRejectsInvalidOrIncompleteData(t *testing.T) {
	logic := NewLogic(fakeDeviceFinder{device: Device{UUID: "camera-1"}}, &fakeVMSOpener{})
	if _, _, _, err := logic.Play(context.Background(), PlayRequest{Cmd: "stop", SubType: "sub", PushModel: "lan", UUID: "camera-1"}); !errors.Is(err, ErrInvalidParameter) {
		t.Fatalf("expected invalid parameter, got %v", err)
	}
	if _, _, _, err := logic.Play(context.Background(), PlayRequest{Cmd: "play", SubType: "sub", PushModel: "lan", UUID: "camera-1"}); !errors.Is(err, ErrSourceUnavailable) {
		t.Fatalf("expected source unavailable, got %v", err)
	}
}

// TestVMSClientProtocol 验证真实路由、鉴权头、请求字段和url响应字段。
func TestVMSClientProtocol(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/vms/video" || request.Header.Get("X-Subject-Saas") != "webMims" {
			t.Fatalf("unexpected request path or header: %s %q", request.URL.Path, request.Header.Get("X-Subject-Saas"))
		}
		var payload VMSVideoRequest
		if err := json.NewDecoder(request.Body).Decode(&payload); err != nil || payload.UUID != "camera-1" || payload.Password != "secret" {
			t.Fatalf("unexpected payload: %#v error=%v", payload, err)
		}
		response.Header().Set("Content-Type", "application/json")
		_, _ = response.Write([]byte(`{"url":"rtmp://media/live/stream","httpFlv":"https://media/live/stream.flv","hls":"https://media/live/stream.m3u8"}`))
	}))
	defer server.Close()
	client := NewVMSClient(config.VideoVMSConfig{SubjectSaaS: "webMims", RequestTimeout: 2 * time.Second})
	result, err := client.Open(context.Background(), server.URL, VMSVideoRequest{UUID: "camera-1", Password: "secret"})
	if err != nil || result.URL != "rtmp://media/live/stream" {
		t.Fatalf("unexpected vms response: %#v error=%v", result, err)
	}
}

// TestVMSClientRejectsFalseSuccess 验证VMS空播放地址不会被Gin当成成功。
func TestVMSClientRejectsFalseSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		_, _ = response.Write([]byte(`{"url":"","httpFlv":"","hls":""}`))
	}))
	defer server.Close()
	client := NewVMSClient(config.VideoVMSConfig{RequestTimeout: 2 * time.Second})
	if _, err := client.Open(context.Background(), server.URL, VMSVideoRequest{}); !errors.Is(err, ErrVMSResponse) {
		t.Fatalf("expected invalid vms response, got %v", err)
	}
}
