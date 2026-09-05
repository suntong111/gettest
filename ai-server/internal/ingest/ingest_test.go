package ingest

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"webmims-ai-server/internal/judge"
)

type alarmWriter struct{ recs []judge.AlarmRecord }

func (f *alarmWriter) WriteAlarm(_ context.Context, rec judge.AlarmRecord) error {
	f.recs = append(f.recs, rec)
	return nil
}

type fakeSaver struct{ saved []string }

func (f *fakeSaver) Save(_ string, name string) (string, error) {
	f.saved = append(f.saved, name)
	return name, nil
}

type fakeBroadcaster struct{ payloads [][]byte }

func (f *fakeBroadcaster) Broadcast(p []byte) { f.payloads = append(f.payloads, p) }

func newTestJob() judge.JobConfig {
	return judge.JobConfig{
		JobID:            "job-1",
		DeviceUUID:       "dev-1",
		JobType:          "区域入侵",
		AlgCode:          "border",
		AreaCoordinate:   `{"region":[{"enable":1,"point":[{"x":0,"y":0},{"x":10,"y":0},{"x":10,"y":10},{"x":0,"y":10}]}]}`,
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

func TestHubHandleDetectionAlarm(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var fw alarmWriter
	var fs fakeSaver
	var fb fakeBroadcaster
	hub := NewHub(&fw, &fs, &fb, zap.NewNop(), 82)
	hub.LoadJobs([]judge.JobConfig{newTestJob()})

	g := gin.New()
	g.POST("/internal/ai/detections", hub.HandleDetection)

	body, _ := json.Marshal(map[string]interface{}{
		"wst": "border",
		"data": map[string]interface{}{
			"deviceUuid": "dev-1",
			"jobId":      "job-1",
			"image":      "data:image/jpeg;base64,/9j/test",
			"data":       []map[string]interface{}{{"x": 2, "y": 2, "w": 2, "h": 2, "score": 0.9, "class": 0}},
		},
	})
	req := httptest.NewRequest(http.MethodPost, "/internal/ai/detections", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	g.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("期望 200, got %d body=%s", w.Code, w.Body.String())
	}
	var resp map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["alarmed"] != true {
		t.Fatalf("应判定为告警, resp=%v", resp)
	}
	if len(fw.recs) != 1 {
		t.Fatalf("应写入 1 条告警, got=%d", len(fw.recs))
	}
	if fw.recs[0].JobID != "job-1" || fw.recs[0].Content != "警戒区内有人闯入！" {
		t.Fatalf("告警记录内容错误: %+v", fw.recs[0])
	}
	if len(fb.payloads) != 1 {
		t.Fatalf("应广播 1 次, got=%d", len(fb.payloads))
	}
	if len(fs.saved) != 1 {
		t.Fatalf("应保存 1 张证据图, got=%d", len(fs.saved))
	}
}

func TestHubHandleDetectionNoMatch(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var fw alarmWriter
	hub := NewHub(&fw, nil, nil, zap.NewNop(), 82)
	hub.LoadJobs([]judge.JobConfig{})
	g := gin.New()
	g.POST("/internal/ai/detections", hub.HandleDetection)
	body, _ := json.Marshal(map[string]interface{}{
		"wst":  "border",
		"data": map[string]interface{}{"deviceUuid": "dev-x", "data": []map[string]interface{}{}},
	})
	req := httptest.NewRequest(http.MethodPost, "/internal/ai/detections", bytes.NewReader(body))
	w := httptest.NewRecorder()
	g.ServeHTTP(w, req)
	if w.Code != http.StatusOK || len(fw.recs) != 0 {
		t.Fatalf("无匹配任务不应落库, code=%d recs=%d", w.Code, len(fw.recs))
	}
}
