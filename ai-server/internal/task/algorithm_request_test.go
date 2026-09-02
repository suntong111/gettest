package task

import (
	"errors"
	"reflect"
	"testing"

	"webmims-ai-server/internal/algorithm"
)

// TestBuildAlgorithmStartRequestDirect 验证普通摄像机按旧MIMS的12字段合同发送取流参数。
func TestBuildAlgorithmStartRequestDirect(t *testing.T) {
	detail := Detail{
		JobID: "job-1", DeviceUUID: "camera-1", JobType: "安全帽检测",
		Device: Device{UUID: "camera-1", IP: "192.168.1.20", Port: 554, UserName: "camera-user", Password: "camera-pass", Manufacturer: "hk", DeviceType: "ipc", ChannelNum: 7},
	}
	want := algorithm.StartRequest{UUID: "camera-1", IP: "192.168.1.20", Port: 554, Username: "camera-user", Password: "camera-pass", Manufacturer: "hk", SubType: "sub", ChannelID: 0, PushModel: "lan", Analysis: "safehat", DeviceType: "ipc", WSPort: 89}
	got, err := BuildAlgorithmStartRequest(detail, map[string]string{"安全帽检测": "safehat"})
	if err != nil {
		t.Fatalf("普通摄像机无法组装AI启动请求: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("普通摄像机请求错误: got=%+v want=%+v", got, want)
	}
}

// TestBuildAlgorithmStartRequestDahua 验证旧MIMS对大华直连设备固定使用channelId=1。
func TestBuildAlgorithmStartRequestDahua(t *testing.T) {
	detail := Detail{JobID: "job-1", DeviceUUID: "camera-1", JobType: "安全帽检测", Device: Device{UUID: "camera-1", IP: "192.168.1.20", Port: 554, Manufacturer: "dh", ChannelNum: 1}}
	got, err := BuildAlgorithmStartRequest(detail, map[string]string{"安全帽检测": "safehat"})
	if err != nil {
		t.Fatal(err)
	}
	if got.ChannelID != 1 {
		t.Fatalf("大华直连通道错误: %d", got.ChannelID)
	}
}

// TestBuildAlgorithmStartRequestNVR 验证NVR地址、密码和通道覆盖统一字段，其余字段沿用设备记录。
func TestBuildAlgorithmStartRequestNVR(t *testing.T) {
	detail := Detail{
		JobID: "job-1", DeviceUUID: "camera-1", JobType: "安全帽检测",
		Device: Device{UUID: "camera-1", IP: "192.168.1.20", Port: 554, UserName: "device-user", Password: "camera-pass", Manufacturer: "dh", DeviceType: "ipc", ChannelNum: 7, NVRIP: "192.168.1.10", NVRPassword: "nvr-pass", NVRChannel: 8},
	}
	got, err := BuildAlgorithmStartRequest(detail, map[string]string{"安全帽检测": "safehat"})
	if err != nil {
		t.Fatal(err)
	}
	if got.IP != "192.168.1.10" || got.Password != "nvr-pass" || got.ChannelID != 8 {
		t.Fatalf("NVR覆盖规则错误: %+v", got)
	}
	if got.Username != "device-user" || got.Port != 554 || got.Manufacturer != "dh" || got.DeviceType != "ipc" {
		t.Fatalf("NVR场景不应改写的设备字段发生变化: %+v", got)
	}
}

// TestBuildAlgorithmStopRequest 验证停止请求沿用启动时的NVR通道和算法会话字段。
func TestBuildAlgorithmStopRequest(t *testing.T) {
	detail := Detail{JobID: "job-1", DeviceUUID: "camera-1", JobType: "安全帽检测", Device: Device{UUID: "camera-1", IP: "192.168.1.20", Port: 554, NVRIP: "192.168.1.10", NVRChannel: 8}}
	want := algorithm.StopRequest{UUID: "camera-1", SubType: "sub", ChannelID: 8, PushModel: "lan", Analysis: "safehat"}
	got, err := BuildAlgorithmStopRequest(detail, map[string]string{"安全帽检测": "safehat"})
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("AI停止请求错误: got=%+v want=%+v err=%v", got, want, err)
	}
}

// TestBuildAlgorithmStartRequestRejectsInvalidData 验证绑定、算法、设备地址、端口和结果通道错误会被拒绝。
func TestBuildAlgorithmStartRequestRejectsInvalidData(t *testing.T) {
	tests := []struct {
		name    string
		detail  Detail
		mapping map[string]string
	}{
		{name: "任务设备绑定不一致", detail: Detail{JobID: "job-1", DeviceUUID: "camera-1", JobType: "安全帽检测", Device: Device{UUID: "camera-2", IP: "192.168.1.20", Port: 554}}, mapping: map[string]string{"安全帽检测": "safehat"}},
		{name: "算法未映射", detail: Detail{JobID: "job-1", DeviceUUID: "camera-1", JobType: "未配置算法", Device: Device{UUID: "camera-1", IP: "192.168.1.20", Port: 554}}, mapping: map[string]string{"安全帽检测": "safehat"}},
		{name: "设备地址为空", detail: Detail{JobID: "job-1", DeviceUUID: "camera-1", JobType: "安全帽检测", Device: Device{UUID: "camera-1", Port: 554}}, mapping: map[string]string{"安全帽检测": "safehat"}},
		{name: "设备端口无效", detail: Detail{JobID: "job-1", DeviceUUID: "camera-1", JobType: "安全帽检测", Device: Device{UUID: "camera-1", IP: "192.168.1.20"}}, mapping: map[string]string{"安全帽检测": "safehat"}},
		{name: "结果通道号为负数", detail: Detail{JobID: "job-1", DeviceUUID: "camera-1", JobType: "安全帽检测", Device: Device{UUID: "camera-1", IP: "192.168.1.20", Port: 554, ChannelNum: -1}}, mapping: map[string]string{"安全帽检测": "safehat"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := BuildAlgorithmStartRequest(test.detail, test.mapping); !errors.Is(err, ErrInvalidAlgorithmStartData) {
				t.Fatalf("期望组装数据错误，实际: %v", err)
			}
		})
	}
}
