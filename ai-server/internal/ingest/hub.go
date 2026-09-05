// Package ingest 接收算法程序推送的检测结果帧，驱动二判，并将告警落库与广播。
package ingest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"webmims-ai-server/internal/judge"
)

// TaskDataWriter 持久化一条告警记录（由 *task.Repository 实现）。
type TaskDataWriter interface {
	WriteAlarm(ctx context.Context, rec judge.AlarmRecord) error
}

// ImageSaver 保存告警证据图（base64 jpg），返回写入后的文件名。
type ImageSaver interface {
	Save(base64Data, name string) (string, error)
}

// Broadcaster 向已订阅的前端推送告警广播。
type Broadcaster interface {
	Broadcast(payload []byte)
}

// Hub 持有全部活跃行为任务的二判运行时，并接收算法程序推送的检测结果帧。
// 检测结果既可通过 HTTP POST /internal/ai/detections 接入，也可通过 WebSocket
// /ws{port}（port=82+channelNum）接入，两者共用 Ingest 进行二判与落库广播。
type Hub struct {
	mu        sync.RWMutex
	jobs      map[string][]*judge.RuntimeJob // deviceUUID -> 该设备的二判任务
	byChannel map[int]*judge.RuntimeJob      // 通道号 -> 二判任务（WebSocket 按路径推导身份）
	writer    TaskDataWriter
	saver     ImageSaver
	broadcast Broadcaster
	log       *zap.Logger
	wsBasePort int
}

// NewHub 创建检测结果接入中心。
func NewHub(writer TaskDataWriter, saver ImageSaver, broadcast Broadcaster, log *zap.Logger, wsBasePort int) *Hub {
	if wsBasePort <= 0 {
		wsBasePort = 82
	}
	return &Hub{
		jobs:       make(map[string][]*judge.RuntimeJob),
		byChannel:  make(map[int]*judge.RuntimeJob),
		writer:     writer,
		saver:      saver,
		broadcast:  broadcast,
		log:        log,
		wsBasePort: wsBasePort,
	}
}

// LoadJobs 用数据库读取的活跃任务初始化二判运行时。重复调用会覆盖旧状态。
func (h *Hub) LoadJobs(jobs []judge.JobConfig) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.jobs = make(map[string][]*judge.RuntimeJob)
	h.byChannel = make(map[int]*judge.RuntimeJob)
	for _, cfg := range jobs {
		rj := judge.NewRuntimeJob(cfg)
		h.jobs[cfg.DeviceUUID] = append(h.jobs[cfg.DeviceUUID], rj)
		if cfg.Channel > 0 {
			h.byChannel[cfg.Channel] = rj
		}
	}
}

// match 按 deviceUuid 找到 wst 匹配的运行时任务。
func (h *Hub) match(deviceUUID, wst string) *judge.RuntimeJob {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, j := range h.jobs[deviceUUID] {
		if j.Config().AlgCode == wst {
			return j
		}
	}
	return nil
}

// resolveByChannel 按 WebSocket 路径推导出的通道号找到对应二判任务。
func (h *Hub) resolveByChannel(channel int) *judge.RuntimeJob {
	if channel <= 0 {
		return nil
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.byChannel[channel]
}

// Channels 返回当前已加载任务使用的通道号集合（用于按 mims 契约启动对应 WebSocket 监听）。
func (h *Hub) Channels() []int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	out := make([]int, 0, len(h.byChannel))
	for ch := range h.byChannel {
		out = append(out, ch)
	}
	return out
}

// Ingest 对一帧检测结果执行二判，命中告警则落库+广播，返回是否匹配到任务与二判结论。
// HTTP 与 WebSocket 两条接入路径共用此入口，保证二判逻辑一致。
func (h *Hub) Ingest(frame judge.DetectionFrame) (matched bool, res judge.AlarmResult, err error) {
	job := h.match(frame.DeviceUUID, frame.Wst)
	if job == nil {
		return false, judge.AlarmResult{}, nil
	}
	res, err = job.Evaluate(frame, time.Now())
	if err != nil {
		return true, res, err
	}
	if res.Alarmed {
		h.persist(context.Background(), res)
	}
	return true, res, nil
}

// HandleDetection 接收算法程序推送的一帧检测结果（与 mims WsMsg 同构，HTTP 形式）。
func (h *Hub) HandleDetection(c *gin.Context) {
	var msg struct {
		Wst  string                `json:"wst"`
		Data judge.DetectionFrame `json:"data"`
	}
	if err := c.ShouldBindJSON(&msg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "BAD_REQUEST", "msg": err.Error()})
		return
	}
	frame := msg.Data
	frame.Wst = msg.Wst
	frame.ReceivedAt = time.Now()

	matched, result, err := h.Ingest(frame)
	if err != nil {
		h.log.Warn("二判失败", zap.String("device", frame.DeviceUUID), zap.Error(err))
		c.JSON(http.StatusUnprocessableEntity, gin.H{"code": "JUDGE_ERROR", "msg": err.Error()})
		return
	}
	if !matched {
		c.JSON(http.StatusOK, gin.H{"accepted": true, "evaluated": false, "reason": "no matching job"})
		return
	}
	if !result.Alarmed {
		c.JSON(http.StatusOK, gin.H{"accepted": true, "alarmed": false})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"accepted": true,
		"alarmed":  true,
		"content":  result.Content,
		"boxes":    len(result.Boxes),
	})
}

// persist 保存证据图、落库并广播一条告警。
func (h *Hub) persist(ctx context.Context, result judge.AlarmResult) {
	// 文件名不得含冒号，Windows 下非法；用 20060102_150405.000 这种无冒号格式保证跨平台可用。
	md5 := fmt.Sprintf("%s_%s.jpg", time.Now().Format("20060102_150405.000"), result.JobID)
	if h.saver != nil && result.Image != "" {
		if _, err := h.saver.Save(result.Image, md5); err != nil {
			h.log.Warn("保存告警证据图失败", zap.Error(err))
		}
	}
	rec := judge.AlarmRecord{
		JobID:      result.JobID,
		JobType:    result.JobType,
		CreateTime: time.Now(),
		Status:     judge.JobStatusIllegal,
		DeviceIP:   result.DeviceIP,
		DeviceName: result.DeviceName,
		Boxes:      result.Boxes,
		Content:    result.Content,
		MD5:        md5,
	}
	if h.writer != nil {
		if err := h.writer.WriteAlarm(ctx, rec); err != nil {
			h.log.Error("写入告警记录失败", zap.Error(err))
		}
	}
	if h.broadcast != nil {
		if payload, err := json.Marshal(result); err == nil {
			h.broadcast.Broadcast(payload)
		}
	}
}
