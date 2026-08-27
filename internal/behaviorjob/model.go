// Package behaviorjob 实现行为分析规则 CRUD、设备规则查询和真实摄像机抓图。
package behaviorjob

import "errors"

var (
	ErrInvalidInput   = errors.New("行为规则参数无效")
	ErrNotFound       = errors.New("行为规则不存在")
	ErrDeviceNotFound = errors.New("设备不存在")
	ErrDeviceHasJob   = errors.New("该设备已经配置行为规则")
	ErrPhotoFailed    = errors.New("摄像机抓图失败")
)

// Job 是前端配置规则表单及播放器规则框共同使用的数据。
type Job struct {
	UUID             string   `json:"uuid"`
	DeviceUUID       string   `json:"deviceUuid"`
	JobName          string   `json:"jobName"`
	JobType          string   `json:"jobType"`
	AreaCoordinate   string   `json:"areaCoordinate"`
	ExecWeek         string   `json:"execWeek"`
	ExecTime         []string `json:"execTime"`
	IllegalThreshold int      `json:"illegalThreshold"`
	IllegalConfirm   int      `json:"illegalConfirm"`
	RepeatTime       int      `json:"repeatTime"`
	Sensitivity      int      `json:"sensitivity"`
	Enable           int      `json:"enable"`
}

// ListFilter 是规则列表的数据筛选条件。
type ListFilter struct {
	UUID       string
	DeviceUUID string
}

// ListResult 保持前端解构使用的 jobInfoList 外层格式。
type ListResult struct {
	Total       int   `json:"total"`
	JobInfoList []Job `json:"jobInfoList"`
}

// DeviceConnection 是抓图所需的现有设备连接字段。
type DeviceConnection struct {
	UUID         string
	ProtocolType string
	IP           string
	Port         int
	UserName     string
	Password     string
}

// PhotoRequest 是 POST /webMims/photo 的前端请求。
type PhotoRequest struct {
	UUID string `json:"uuid" binding:"required"`
}
