package task

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"webmims-ai-server/internal/algorithm"
)

type fakeRepository struct{ item Detail }

// Find 返回测试预置的行为任务。
func (f fakeRepository) Find(context.Context, string) (Detail, error) { return f.item, nil }

// ValidateBinding 验证测试任务和设备UUID仍保持原有关联。
func (f fakeRepository) ValidateBinding(_ context.Context, jobID, deviceUUID string) error {
	if jobID != f.item.JobID || deviceUUID != f.item.DeviceUUID {
		return ErrBindingMismatch
	}
	return nil
}

type fakeMedia struct {
	opened string
	closed string
	opens  int
}

// OpenBoard 记录测试中注册到live-server1的结果流。
func (f *fakeMedia) OpenBoard(_ context.Context, streamName, _ string) (MediaResult, error) {
	f.opened = streamName
	f.opens++
	return MediaResult{Status: "started", RTMP: "rtmp://media/live/" + streamName, HTTPFLV: "https://media/live/" + streamName + ".flv", HLS: "https://media/live/" + streamName + ".m3u8"}, nil
}

// CloseBoard 记录测试中被停止的单条结果流。
func (f *fakeMedia) CloseBoard(_ context.Context, streamName string) error {
	f.closed = streamName
	return nil
}

// TestBoardTaskLifecycle 验证开发板任务只使用规则UUID建立和停止单条结果流。
func TestBoardTaskLifecycle(t *testing.T) {
	repo := fakeRepository{item: Detail{JobID: "job-123", DeviceUUID: "camera-1", AnalysisType: 2, Enable: 1}}
	media := &fakeMedia{}
	service := NewService(repo, media, nil)
	result, err := service.Start(context.Background(), StartRequest{JobID: "job-123", DeviceUUID: "camera-1", Mode: ModeBoard, BoardRTSPURL: "rtsp://board-user:board-pass@board/live/result"})
	if err != nil {
		t.Fatal(err)
	}
	if result.StreamName != "ai-job-123" || media.opened != "ai-job-123" || result.HTTPFLV != "https://media/live/ai-job-123.flv" {
		t.Fatalf("开发板结果流映射错误: %+v", result)
	}
	if _, err := service.Start(context.Background(), StartRequest{JobID: "job-123", DeviceUUID: "camera-1", Mode: ModeBoard, BoardRTSPURL: "rtsp://board-user:board-pass@board/live/result"}); err != nil || media.opens != 1 {
		t.Fatalf("重复启动不应重复增加媒体引用: err=%v opens=%d", err, media.opens)
	}
	if err := service.Stop(context.Background(), "job-123", "camera-1"); err != nil {
		t.Fatal(err)
	}
	if media.closed != "ai-job-123" {
		t.Fatalf("停止了错误的结果流: %s", media.closed)
	}
}

// TestPrepareServerStartRequest 验证服务器模式按旧MIMS规则将NVR取流参数和算法字段组装给AI。
func TestPrepareServerStartRequest(t *testing.T) {
	detail := Detail{
		JobID: "job-123", DeviceUUID: "camera-1", JobType: "安全帽检测", AnalysisType: 2, Enable: 1,
		Device: Device{UUID: "camera-1", IP: "192.168.1.20", Port: 554, UserName: "camera-user", Password: "camera-pass", Manufacturer: "hk", DeviceType: "ipc", ChannelNum: 7, NVRIP: "192.168.1.10", NVRPassword: "nvr-pass", NVRChannel: 8},
	}
	service := NewService(fakeRepository{item: detail}, &fakeMedia{}, map[string]string{"安全帽检测": "safehat"})
	got, err := service.prepareServerStartRequest(detail)
	if err != nil {
		t.Fatal(err)
	}
	want := algorithm.StartRequest{UUID: "camera-1", IP: "192.168.1.10", Port: 554, Username: "camera-user", Password: "nvr-pass", Manufacturer: "hk", SubType: "sub", ChannelID: 8, PushModel: "lan", Analysis: "safehat", DeviceType: "ipc", WSPort: 89}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("服务器AI请求组装错误: got=%+v want=%+v", got, want)
	}
}

// TestServerTaskWaitsForAIContractAfterPreparation 验证字段准备完成后仍不会猜测AI地址并发送请求。
func TestServerTaskWaitsForAIContractAfterPreparation(t *testing.T) {
	detail := Detail{JobID: "job-123", DeviceUUID: "camera-1", JobType: "安全帽检测", AnalysisType: 2, Enable: 1, Device: Device{UUID: "camera-1", IP: "192.168.1.20", Port: 554, ChannelNum: 1}}
	service := NewService(fakeRepository{item: detail}, &fakeMedia{}, map[string]string{"安全帽检测": "safehat"})
	_, err := service.Start(context.Background(), StartRequest{JobID: "job-123", DeviceUUID: "camera-1", Mode: ModeServer})
	if !errors.Is(err, ErrProviderPending) {
		t.Fatalf("字段准备完成后应等待AI部门协议，实际: %v", err)
	}
}

// TestBoardTaskRejectsWrongBinding 验证规则不会被绑定到另一台摄像机。
func TestBoardTaskRejectsWrongBinding(t *testing.T) {
	repo := fakeRepository{item: Detail{JobID: "job-123", DeviceUUID: "camera-1", AnalysisType: 2, Enable: 1}}
	service := NewService(repo, &fakeMedia{}, nil)
	_, err := service.Start(context.Background(), StartRequest{JobID: "job-123", DeviceUUID: "camera-2", Mode: ModeBoard, BoardRTSPURL: "rtsp://board-user:board-pass@board/live/result"})
	if !errors.Is(err, ErrBindingMismatch) {
		t.Fatalf("期望绑定错误，实际%v", err)
	}
}

// TestBoardRTSPMustCarryCredentials 把live-server1已证实的取流门槛固定在ai-server侧：
// 缺少用户名或密码的RTSP会被live-server1以400拒绝，因此必须在本地就拦截，
// 不能放行后再把参数错误误报成"媒体服务不可用"。
func TestBoardRTSPMustCarryCredentials(t *testing.T) {
	cases := map[string]struct {
		url   string
		valid bool
	}{
		"带用户名密码":        {"rtsp://admin:pass@192.168.1.9:554/Streaming/Channels/101", true},
		"缺少密码":          {"rtsp://admin@192.168.1.9:554/live/1", false},
		"完全无认证":         {"rtsp://192.168.1.9:554/live/1", false},
		"密码为空":          {"rtsp://admin:@192.168.1.9:554/live/1", true},
		"非rtsp协议":       {"http://admin:pass@192.168.1.9/live/1", false},
		"缺少主机":          {"rtsp://admin:pass@/live/1", false},
	}
	for name, item := range cases {
		if got := validRTSP(item.url); got != item.valid {
			t.Fatalf("%s: validRTSP(%q)=%v, 期望%v", name, item.url, got, item.valid)
		}
	}
}

// TestBoardTaskRejectsUnauthenticatedRTSP 验证开发板地址缺少认证时不会调用下游媒体服务。
func TestBoardTaskRejectsUnauthenticatedRTSP(t *testing.T) {
	repo := fakeRepository{item: Detail{JobID: "job-123", DeviceUUID: "camera-1", AnalysisType: 2, Enable: 1}}
	media := &fakeMedia{}
	service := NewService(repo, media, nil)
	_, err := service.Start(context.Background(), StartRequest{JobID: "job-123", DeviceUUID: "camera-1", Mode: ModeBoard, BoardRTSPURL: "rtsp://board/live/result"})
	if !errors.Is(err, ErrInvalidParameter) {
		t.Fatalf("缺少认证的RTSP应返回参数错误，实际%v", err)
	}
	if media.opens != 0 {
		t.Fatalf("不应向下游媒体服务发起拉流，实际调用%d次", media.opens)
	}
}
