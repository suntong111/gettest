package task

import (
	"context"
	"errors"
	"testing"
)

type fakeRepository struct{ item Detail }

func (f fakeRepository) Find(context.Context, string) (Detail, error) { return f.item, nil }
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

func (f *fakeMedia) OpenBoard(_ context.Context, streamName, _ string) (MediaResult, error) {
	f.opened = streamName
	f.opens++
	return MediaResult{Status: "started", RTMP: "rtmp://media/live/" + streamName, HTTPFLV: "https://media/live/" + streamName + ".flv", HLS: "https://media/live/" + streamName + ".m3u8"}, nil
}
func (f *fakeMedia) CloseBoard(_ context.Context, streamName string) error {
	f.closed = streamName
	return nil
}

// TestBoardTaskLifecycle 验证开发板任务只使用规则UUID建立和停止单条结果流。
func TestBoardTaskLifecycle(t *testing.T) {
	repo := fakeRepository{item: Detail{JobID: "job-123", DeviceUUID: "camera-1", AnalysisType: 2, Enable: 1}}
	media := &fakeMedia{}
	service := NewService(repo, media)
	result, err := service.Start(context.Background(), StartRequest{JobID: "job-123", DeviceUUID: "camera-1", Mode: ModeBoard, BoardRTSPURL: "rtsp://board/live/result"})
	if err != nil {
		t.Fatal(err)
	}
	if result.StreamName != "ai-job-123" || media.opened != "ai-job-123" || result.HTTPFLV != "https://media/live/ai-job-123.flv" {
		t.Fatalf("开发板结果流映射错误: %+v", result)
	}
	if _, err := service.Start(context.Background(), StartRequest{JobID: "job-123", DeviceUUID: "camera-1", Mode: ModeBoard, BoardRTSPURL: "rtsp://board/live/result"}); err != nil || media.opens != 1 {
		t.Fatalf("重复启动不应重复增加媒体引用: err=%v opens=%d", err, media.opens)
	}
	if err := service.Stop(context.Background(), "job-123", "camera-1"); err != nil {
		t.Fatal(err)
	}
	if media.closed != "ai-job-123" {
		t.Fatalf("停止了错误的结果流: %s", media.closed)
	}
}

// TestServerTaskWaitsForProviderContract 验证未取得AI部门协议时不会伪造服务器HTTP调用。
func TestServerTaskWaitsForProviderContract(t *testing.T) {
	repo := fakeRepository{item: Detail{JobID: "job-123", DeviceUUID: "camera-1", AnalysisType: 2, Enable: 1}}
	service := NewService(repo, &fakeMedia{})
	_, err := service.Start(context.Background(), StartRequest{JobID: "job-123", DeviceUUID: "camera-1", Mode: ModeServer})
	if !errors.Is(err, ErrProviderPending) {
		t.Fatalf("期望协议待确认错误，实际%v", err)
	}
}

// TestBoardTaskRejectsWrongBinding 验证规则不会被绑定到另一台摄像机。
func TestBoardTaskRejectsWrongBinding(t *testing.T) {
	repo := fakeRepository{item: Detail{JobID: "job-123", DeviceUUID: "camera-1", AnalysisType: 2, Enable: 1}}
	service := NewService(repo, &fakeMedia{})
	_, err := service.Start(context.Background(), StartRequest{JobID: "job-123", DeviceUUID: "camera-2", Mode: ModeBoard, BoardRTSPURL: "rtsp://board/live/result"})
	if !errors.Is(err, ErrBindingMismatch) {
		t.Fatalf("期望绑定错误，实际%v", err)
	}
}
