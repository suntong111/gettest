// Package task 实现独立AI编排服务的任务模型。
package task

// ExecutionMode 表示分析程序实际运行位置，不复用设备analysisType。
type ExecutionMode string

const (
	ModeServer ExecutionMode = "server"
	ModeBoard  ExecutionMode = "board"
)

// StartRequest 是WebMims以后调用独立ai-server时使用的内部请求。
type StartRequest struct {
	JobID        string        `json:"jobId" binding:"required"`
	DeviceUUID   string        `json:"deviceUuid" binding:"required"`
	Mode         ExecutionMode `json:"mode" binding:"required"`
	BoardRTSPURL string        `json:"boardRtspUrl,omitempty"`
}

// StopRequest 用于停止单个AI结果流，不影响ZLM中的其他摄像机。
type StopRequest struct {
	DeviceUUID string `json:"deviceUuid" binding:"required"`
}

// Result 是任务编排结果；HTTP-FLV和HLS供未来/webMims/video选择使用。
type Result struct {
	JobID      string        `json:"jobId"`
	DeviceUUID string        `json:"deviceUuid"`
	Mode       ExecutionMode `json:"mode"`
	Status     string        `json:"status"`
	StreamName string        `json:"streamName,omitempty"`
	RTMP       string        `json:"rtmp,omitempty"`
	HTTPFLV    string        `json:"httpFlv,omitempty"`
	HLS        string        `json:"hls,omitempty"`
	Message    string        `json:"message,omitempty"`
}

// Detail 是从现有数据库读取的行为规则和设备信息，仅供ai-server内部使用。
type Detail struct {
	JobID            string
	DeviceUUID       string
	JobType          string
	AnalysisType     int
	Enable           int
	JobName          string
	AreaCoordinate   string
	ExecWeek         string
	ExecTime         string
	IllegalThreshold int
	IllegalConfirm   int
	RepeatTime       int
	Sensitivity      int
	Device           Device
}

// Device 保存服务器AI按旧MIMS规则组装取流请求所需的设备和NVR数据，不会返回给调用方。
// NVR存在时，NVR地址、密码、通道会覆盖到algorithm.StartRequest的统一字段。
type Device struct {
	UUID         string
	DeviceID     string
	DeviceName   string
	IP           string
	Port         int
	UserName     string
	Password     string
	Manufacturer string
	DeviceType   string
	VMSURL       string
	ChannelNum   int
	NVRIP        string
	NVRPassword  string
	NVRChannel   int
}

// AcceptedResponse 是停止接口的稳定响应。
type AcceptedResponse struct {
	Accepted bool   `json:"accepted"`
	Message  string `json:"message,omitempty"`
}

// ErrorResponse 是独立AI编排接口的统一错误响应。
type ErrorResponse struct {
	Code string `json:"code"`
	Msg  string `json:"msg"`
}
