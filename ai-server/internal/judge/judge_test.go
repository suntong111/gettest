package judge

import (
	"encoding/json"
	"testing"
	"time"
)

// squareRegion 是一个 [0,0]-[10,10] 的正方形标定区域（启用）。
func squareRegion() string {
	cfg := RegionCfg{Region: []RegionInfo{{Enable: 1, Point: []RegionPoint{
		{X: 0, Y: 0}, {X: 10, Y: 0}, {X: 10, Y: 10}, {X: 0, Y: 10},
	}}}}
	b, _ := json.Marshal(cfg)
	return string(b)
}

func baseConfig() JobConfig {
	return JobConfig{
		JobID:            "job-1",
		DeviceUUID:       "dev-1",
		JobType:          "区域入侵",
		AlgCode:          "border",
		AreaCoordinate:   squareRegion(),
		ExecWeek:         "1,2,3,4,5,6,7",
		ExecTime:         "00:00:00~23:59:59",
		IllegalThreshold: 0,
		IllegalConfirm:   0,
		RepeatTime:       0,
		Sensitivity:      5,
		Enable:           1,
		DeviceIP:         "192.168.1.10",
		DeviceName:       "测试摄像机",
	}
}

func boxInside() DetectionBox {
	return DetectionBox{X: 2, Y: 2, W: 2, H: 2, Score: 0.9, Class: 0}
}

func TestPointInPolygon(t *testing.T) {
	region := RegionCfg{}
	_ = json.Unmarshal([]byte(squareRegion()), &region)
	if got := pointInPolygon(3, 3, region); got != 1 {
		t.Fatalf("点(3,3)应在区域内, got=%d", got)
	}
	if got := pointInPolygon(21, 21, region); got != 0 {
		t.Fatalf("点(21,21)应在区域外, got=%d", got)
	}
	// 无启用区域时默认可用
	empty := RegionCfg{Region: []RegionInfo{{Enable: 0, Point: []RegionPoint{{X: 0, Y: 0}}}}}	
	if got := pointInPolygon(99, 99, empty); got != 1 {
		t.Fatalf("无启用区域应默认可用, got=%d", got)
	}
}

func TestCheckActive(t *testing.T) {
	now := time.Now()
	todayCode := weekDayMap[now.Weekday()]
	other := "2"
	if todayCode == "2" {
		other = "3"
	}
	active := baseConfig()
	active.ExecWeek = todayCode
	if !NewRuntimeJob(active).CheckActive(now) {
		t.Fatal("应包含今天且全天启用, 却判定为非激活")
	}
	inactive := baseConfig()
	inactive.ExecWeek = other
	if NewRuntimeJob(inactive).CheckActive(now) {
		t.Fatal("不应包含今天, 却判定为激活")
	}
	disabled := baseConfig()
	disabled.Enable = 0
	if NewRuntimeJob(disabled).CheckActive(now) {
		t.Fatal("enable=0 应判定为非激活")
	}
}

func TestEvaluateImmediateAlarm(t *testing.T) {
	job := NewRuntimeJob(baseConfig()) // confirm=0 -> 首帧即报
	frame := DetectionFrame{DeviceUUID: "dev-1", JobID: "job-1", Wst: "border", Boxes: []DetectionBox{boxInside()}}
	res, err := job.Evaluate(frame, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if !res.Alarmed {
		t.Fatal("框在区域内应满足违规并立即告警")
	}
	if res.Content != "警戒区内有人闯入！" {
		t.Fatalf("告警文案错误: %s", res.Content)
	}
	if len(res.Boxes) != 1 {
		t.Fatalf("应回传1个违规框, got=%d", len(res.Boxes))
	}
}

func TestEvaluateROIOutside(t *testing.T) {
	job := NewRuntimeJob(baseConfig())
	frame := DetectionFrame{DeviceUUID: "dev-1", JobID: "job-1", Wst: "border", Boxes: []DetectionBox{
		{X: 20, Y: 20, W: 2, H: 2, Score: 0.9, Class: 0},
	}}
	res, _ := job.Evaluate(frame, time.Now())
	if res.Alarmed {
		t.Fatal("框在区域外不应告警")
	}
}

func TestEvaluateSensitivityThreshold(t *testing.T) {
	cfg := baseConfig()
	cfg.Sensitivity = 5 // 阈值 0.5
	job := NewRuntimeJob(cfg)
	frame := DetectionFrame{DeviceUUID: "dev-1", JobID: "job-1", Wst: "border", Boxes: []DetectionBox{
		{X: 2, Y: 2, W: 2, H: 2, Score: 0.3, Class: 0}, // 低于阈值
	}}
	res, _ := job.Evaluate(frame, time.Now())
	if res.Alarmed {
		t.Fatal("分数低于灵敏度阈值不应告警")
	}
}

func TestEvaluateSustainedConfirm(t *testing.T) {
	cfg := baseConfig()
	cfg.IllegalConfirm = 5 // 需持续 5 秒
	job := NewRuntimeJob(cfg)
	t0 := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	frame := DetectionFrame{DeviceUUID: "dev-1", JobID: "job-1", Wst: "border", Boxes: []DetectionBox{boxInside()}}
	// 第一帧：进入违规但未达确认时长
	r1, _ := job.Evaluate(frame, t0)
	if r1.Alarmed {
		t.Fatal("首帧不应立即告警（需持续确认 5s）")
	}
	// 5 秒后：达到确认时长
	r2, _ := job.Evaluate(frame, t0.Add(6*time.Second))
	if !r2.Alarmed {
		t.Fatal("持续超过确认时长后应告警")
	}
	// 中断后：违规计数清零，需重新累计
	empty := DetectionFrame{DeviceUUID: "dev-1", JobID: "job-1", Wst: "border", Boxes: []DetectionBox{
		{X: 20, Y: 20, W: 2, H: 2, Score: 0.9, Class: 0},
	}}
	job.Evaluate(empty, t0.Add(7*time.Second))
	r3, _ := job.Evaluate(frame, t0.Add(8*time.Second))
	if r3.Alarmed {
		t.Fatal("中断后违规计数应清零，不应立即告警")
	}
}

func TestEvaluateRepeatSuppression(t *testing.T) {
	cfg := baseConfig()
	cfg.IllegalConfirm = 10
	cfg.RepeatTime = 100 // 间隔 100s，抑制窗口 90s
	job := NewRuntimeJob(cfg)
	t0 := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	frame := DetectionFrame{DeviceUUID: "dev-1", JobID: "job-1", Wst: "border", Boxes: []DetectionBox{boxInside()}}
	// 首帧（t0）进入违规但未达确认时长（10s），不应告警
	r0, _ := job.Evaluate(frame, t0)
	if r0.Alarmed {
		t.Fatal("首帧不应立即告警（需持续确认 10s）")
	}
	// t0+11s：达到确认时长，发出首次告警
	r1, _ := job.Evaluate(frame, t0.Add(11*time.Second))
	if !r1.Alarmed {
		t.Fatal("持续超过确认时长后应首次告警")
	}
	// t0+16s（在抑制窗口 90s 内）不应再次告警
	r2, _ := job.Evaluate(frame, t0.Add(16*time.Second))
	if r2.Alarmed {
		t.Fatal("重复抑制窗口内不应再次告警")
	}
	// t0+116s：抑制窗口已过的首帧仅重新打开违规计时（LastIllegalTimeMs 归零需重新累计）。
	r3, _ := job.Evaluate(frame, t0.Add(116*time.Second))
	if r3.Alarmed {
		t.Fatal("抑制窗口过后首帧不应立即告警，需重新累计确认时长")
	}
	// t0+126s：距 +116s 已满足 10s 持续确认，且仍在抑制窗口外，应再次告警。
	r4, _ := job.Evaluate(frame, t0.Add(126*time.Second))
	if !r4.Alarmed {
		t.Fatal("超出重复抑制窗口且重新满足确认时长后应再次告警")
	}
}

func TestEvaluateWstMismatch(t *testing.T) {
	job := NewRuntimeJob(baseConfig())
	frame := DetectionFrame{DeviceUUID: "dev-1", JobID: "job-1", Wst: "safehat", Boxes: []DetectionBox{boxInside()}}
	res, _ := job.Evaluate(frame, time.Now())
	if res.Alarmed {
		t.Fatal("wst 与任务算法码不匹配不应告警")
	}
}
