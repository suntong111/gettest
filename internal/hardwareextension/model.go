// Package hardwareextension 实现传感器读取和电池配置，不模拟硬件采集或控制结果。
package hardwareextension

import "errors"

var (
	ErrInvalidParameter = errors.New("硬件扩展参数无效")
	ErrNotFound         = errors.New("配置不存在")
	ErrProtocolMissing  = errors.New("电池控制器协议尚未接入")
	ErrAuditFailed      = errors.New("放电拒绝记录保存失败")
)

// DetectorItem 是传感器选择框需要的真实数据库记录摘要。
type DetectorItem struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}

// DetectorListResult 保持 Sensor/config.js 使用的 list 外层。
type DetectorListResult struct {
	List []DetectorItem `json:"list"`
}

// Detector 是 Sensor/sensor.vue 周期读取的传感器数据库快照。
type Detector struct {
	UUID   string  `json:"uuid"`
	Name   string  `json:"name"`
	Status string  `json:"status"`
	Value  float64 `json:"value"`
}

// BatteryConfig 是现有 s_mims_battery 表和前端电池配置表单的共同模型。
type BatteryConfig struct {
	UUID           string `json:"uuid"`
	DeviceIP       string `json:"deviceIp"`
	BatteryID      string `json:"batteryId"`
	BatteryIP      string `json:"batteryIp"`
	BatteryPort    int    `json:"batteryPort"`
	BatteryType    string `json:"batteryType"`
	BatteryBPS     int    `json:"batteryBps"`
	DischargeCycle int    `json:"dischargeCycle"`
	DischargeTime  string `json:"dischargeTime"`
}

// BatteryStatus 是前端电池详情需要的字段以及后续真实采集所需的质量标识。
// 当前没有控制器协议时，接口不会把 dataSource=mock 的记录冒充实时状态返回。
type BatteryStatus struct {
	BatteryIP     string  `json:"batteryIp"`
	Status        string  `json:"status"`
	BatteryPort   int     `json:"batteryPort"`
	DeviceName    string  `json:"deviceName"`
	BatteryID     string  `json:"batteryId"`
	DianLiang     float64 `json:"dianLiang"`
	BatteryType   string  `json:"batteryType"`
	DianYa        float64 `json:"dianYa"`
	BatteryBPS    int     `json:"batteryBps"`
	DianLiu       float64 `json:"dianLiu"`
	OutV1         float64 `json:"outV1"`
	OutV2         float64 `json:"outV2"`
	DischargeTime string  `json:"dischargeTime"`
	CollectedAt   string  `json:"collectedAt"`
	Quality       string  `json:"quality"`
	LastError     string  `json:"lastError"`
	DataSource    string  `json:"dataSource"`
}

// BatteryDischargeRequest 是旧前端通过查询参数提交的维护放电请求。
type BatteryDischargeRequest struct {
	DeviceUUID string `form:"deviceUuid" binding:"required"`
	ApprovalNo string `form:"approvalNo"`
}

// BatteryCommandAudit 保存一次未下发或已下发命令的完整审计状态。
type BatteryCommandAudit struct {
	RequestID     string
	BatteryUUID   string
	DeviceUUID    string
	CommandType   string
	State         string
	RequestedBy   string
	ApprovalNo    string
	ResultCode    string
	ResultMessage string
	PayloadHash   string
}

// DeleteBatteryRequest 是 DELETE /webMims/battery 的查询参数。
type DeleteBatteryRequest struct {
	ID string `form:"id" binding:"required"`
}
