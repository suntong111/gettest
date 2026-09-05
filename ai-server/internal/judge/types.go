// Package judge 实现与 mims 一致的二判（第二次判定）逻辑。
// 该包不依赖数据库、HTTP 或具体传输层，便于单元测试与离线验证。
package judge

import "time"

// DetectionBox 是算法程序回报的单个检测框，字段与 mims protos.DetectionBox 一一对应。
type DetectionBox struct {
	X     float32 `json:"x"`
	Y     float32 `json:"y"`
	W     float32 `json:"w"`
	H     float32 `json:"h"`
	Score float32 `json:"score"`
	Class int     `json:"class"`
}

// DetectionFrame 是算法程序推送的一帧检测结果（与 mims WsMsg 的 data 字段同构）。
type DetectionFrame struct {
	DeviceUUID string         `json:"deviceUuid"`
	JobID      string         `json:"jobId"`
	Wst        string         `json:"-"` // 算法码（如 border/safehat），由外层消息的 wst 填入
	Image      string         `json:"image"` // base64 jpg 证据图
	Boxes      []DetectionBox `json:"data"`
	ReceivedAt time.Time      `json:"-"`
}

// RegionPoint 多边形顶点。
type RegionPoint struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// RegionInfo 单个标定区域。
type RegionInfo struct {
	Enable int           `json:"enable"`
	Point  []RegionPoint `json:"point"`
}

// RegionCfg 标定区域配置，由 s_mims_behavior_job.areaCoordinate 的 JSON 解析得到。
type RegionCfg struct {
	Region []RegionInfo `json:"region"`
}

// JobConfig 是二判所需的静态配置，来源于行为任务 + 算法映射得到的算法码。
type JobConfig struct {
	JobID            string
	DeviceUUID       string
	JobType          string // 中文任务类型，例如 区域入侵
	AlgCode          string // 算法码，例如 border，用于匹配 wst
	AreaCoordinate   string // JSON RegionCfg
	ExecWeek         string // 例如 2,3,4,5,6,7,1（周日=1）
	ExecTime         string // 例如 08:00:00~18:00:00
	IllegalThreshold int    // 触发违规所需目标数量
	IllegalConfirm   int    // 违规确认时间，秒
	RepeatTime       int    // 重复报警间隔，秒
	Sensitivity      int    // 灵敏度 1~10
	Enable           int    // 0 不启用，1 启用
	DeviceIP         string
	DeviceName       string
	Channel          int    // 设备通道号（device.channelNum）；>0 时启用独立 WebSocket 端口 82+Channel 接入检测结果
}

// RuntimeJob 在 JobConfig 基础上维护二判运行时状态（毫秒时间戳）。
type RuntimeJob struct {
	cfg JobConfig
	// 运行时状态，单位毫秒，用于持续确认与重复抑制
	LastIllegalTimeMs int64
	LastAlarmTimeMs   int64
	IsIllegal         string
}

// 二判状态常量，与 mims JobStatusNormal/JobStatusIllegal 对齐。
const (
	JobStatusNormal  = "normal"
	JobStatusIllegal = "illegal"
)

// NewRuntimeJob 创建二判运行时任务。
func NewRuntimeJob(cfg JobConfig) *RuntimeJob {
	return &RuntimeJob{cfg: cfg, IsIllegal: JobStatusNormal}
}

// Config 返回任务静态配置。
func (j *RuntimeJob) Config() JobConfig { return j.cfg }

// AlarmRecord 是落库 s_mims_task_data 的告警记录。
type AlarmRecord struct {
	UUID       string
	JobID      string
	JobType    string
	CreateTime time.Time
	Status     string
	DeviceIP   string
	DeviceName string
	Boxes      []DetectionBox
	Content    string
	MD5        string
}

// AlarmResult 是单帧二判的结论。
type AlarmResult struct {
	Alarmed    bool
	Boxes      []DetectionBox
	Content    string
	JobType    string
	AlgCode    string
	Image      string
	JobID      string
	DeviceIP   string
	DeviceName string
}
