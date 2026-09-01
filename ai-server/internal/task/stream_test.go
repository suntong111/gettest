package task

import "testing"

// TestBuildOutputRTSP 验证输出RTSP严格使用行为规则UUID绑定。
func TestBuildOutputRTSP(t *testing.T) {
	result, err := BuildOutputRTSP("rtsp://192.168.3.9:8554/live/source", "job-123")
	if err != nil {
		t.Fatal(err)
	}
	if result != "rtsp://192.168.3.9:8554/live/ai-job-123" {
		t.Fatalf("输出地址错误: %s", result)
	}
}

// TestBuildOutputRTSPRejectsHTTP 验证浏览器HTTP-FLV地址不能冒充AI推流地址。
func TestBuildOutputRTSPRejectsHTTP(t *testing.T) {
	if _, err := BuildOutputRTSP("https://media/live/source.flv", "job-123"); err == nil {
		t.Fatal("应拒绝非RTSP地址")
	}
}
