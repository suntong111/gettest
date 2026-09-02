package algorithm

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// TestStartContract 验证旧WebMims传给VMS的12字段能够原名序列化。
func TestStartContract(t *testing.T) {
	request := StartRequest{
		UUID: "device-1", IP: "192.168.1.20", Port: 554, Username: "admin", Password: "secret",
		Manufacturer: "dh", SubType: "sub", ChannelID: 1, PushModel: "lan", Analysis: "safehat", DeviceType: "ipc", WSPort: 83,
	}
	if err := request.Validate(); err != nil {
		t.Fatalf("合法AI启动参数被拒绝: %v", err)
	}
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{`"uuid"`, `"ip"`, `"port"`, `"username"`, `"password"`, `"manufacturer"`, `"subType"`, `"channelId"`, `"pushModel"`, `"analysis"`, `"deviceType"`, `"wsPort"`} {
		if !strings.Contains(string(body), field) {
			t.Fatalf("启动请求缺少旧MIMS字段%s: %s", field, body)
		}
	}
	var fields map[string]any
	if err := json.Unmarshal(body, &fields); err != nil || len(fields) != 12 {
		t.Fatalf("启动请求必须严格为12个JSON字段: fields=%v err=%v", fields, err)
	}
}

// TestResponseAndStopContracts 验证旧VMS响应字段和停止字段保持原名。
func TestResponseAndStopContracts(t *testing.T) {
	response, _ := json.Marshal(StartResult{URL: "rtmp://media/live/device-1", HLS: "/live/device-1.m3u8", HTTPFLV: "/live/device-1.flv"})
	if string(response) != `{"url":"rtmp://media/live/device-1","hls":"/live/device-1.m3u8","httpFlv":"/live/device-1.flv"}` {
		t.Fatalf("旧VMS响应字段错误: %s", response)
	}
	stop := StopRequest{UUID: "device-1", SubType: "sub", ChannelID: 1, PushModel: "lan", Analysis: "safehat"}
	if err := stop.Validate(); err != nil {
		t.Fatalf("合法停止请求被拒绝: %v", err)
	}
	query, err := stop.Query()
	if err != nil || query.Encode() != "analysis=safehat&channelId=1&pushModel=lan&subtype=sub&uuid=device-1" {
		t.Fatalf("停止Query字段或大小写错误: query=%v err=%v", query, err)
	}
}

// TestInvalidContracts 验证旧MIMS已确定的必填语义不会被非法值绕过。
func TestInvalidContracts(t *testing.T) {
	if err := (StartRequest{UUID: "device-1", Port: 554, SubType: "sub", PushModel: "lan", Analysis: "safehat", WSPort: 83}).Validate(); !errors.Is(err, ErrInvalidStartRequest) {
		t.Fatalf("缺少设备IP应被拒绝，实际: %v", err)
	}
	if err := (StopRequest{UUID: "device-1", SubType: "sub", PushModel: "lan"}).Validate(); !errors.Is(err, ErrInvalidStopRequest) {
		t.Fatalf("缺少算法的停止请求应被拒绝，实际: %v", err)
	}
}

// TestBuildMIMSResultWSPort 验证MIMS的82加通道号规则和边界。
func TestBuildMIMSResultWSPort(t *testing.T) {
	port, err := BuildMIMSResultWSPort(1)
	if err != nil || port != 83 {
		t.Fatalf("MIMS WS端口计算错误: port=%d err=%v", port, err)
	}
	if _, err := BuildMIMSResultWSPort(-1); !errors.Is(err, ErrInvalidChannelNum) {
		t.Fatalf("负通道号应被拒绝，实际: %v", err)
	}
}
