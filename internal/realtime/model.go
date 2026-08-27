// Package realtime 实现旧 WebMims 普通 JSON WebSocket 的实时事件推送。
package realtime

import "time"

// Event 是前端 socket.ts 统一消费的消息外层。
type Event struct {
	WST  string `json:"wst"`
	Data any    `json:"data"`
}

// DetectionBox 是报警算法写入数据库的真实目标框。
type DetectionBox struct {
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	W     float64 `json:"w"`
	H     float64 `json:"h"`
	Score float64 `json:"score"`
	Class int     `json:"class"`
}

// AlarmEvent 严格保持旧前端 border 消息读取的字段名。
type AlarmEvent struct {
	DeviceUUID     string         `json:"deviceUuid"`
	DeviceIP       string         `json:"deviceIp"`
	DeviceName     string         `json:"deviceName"`
	JobName        string         `json:"jobName"`
	JobType        string         `json:"jobType"`
	AlarmTime      string         `json:"alarmTime"`
	AlarmMsg       string         `json:"alarmMsg"`
	AreaCoordinate string         `json:"areaCoordinate"`
	Total          int            `json:"total"`
	Image          string         `json:"image"`
	Data           []DetectionBox `json:"data"`
	MD5            string         `json:"md5,omitempty"`
}

// AlarmCursor 标识已经推送到的最后一条真实报警记录。
type AlarmCursor struct {
	CreateTime time.Time
	UUID       string
}

// alarmRecord 是数据库扫描后、转换为 WebSocket 消息前的内部模型。
type alarmRecord struct {
	Cursor AlarmCursor
	Event  AlarmEvent
	Boxes  string
}
