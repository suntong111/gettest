// Package homepage 实现当前组态首页使用的统计、报警视频和机器状态只读接口。
package homepage

import "errors"

var ErrInvalidParameter = errors.New("首页查询参数错误")

// AlarmTypeCount 是当天报警按真实 jobType 聚合的数量。
type AlarmTypeCount struct {
	JobType string `json:"jobType"`
	Count   int64  `json:"count"`
}

// TodayAlarmResult 是报警统计卡片要求的外层响应。
type TodayAlarmResult struct {
	Total int64            `json:"total"`
	List  []AlarmTypeCount `json:"list"`
}

// DateCount 是最近七天中一天的真实报警数量。
type DateCount struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

// LastDaysResult 是报警折线图要求的外层响应。
type LastDaysResult struct {
	List []DateCount `json:"list"`
}

// DeviceClass 是从设备表真实 deviceType 去重得到的选项。
type DeviceClass struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

// DeviceClassResult 是设备类型下拉框要求的外层响应。
type DeviceClassResult struct {
	List []DeviceClass `json:"list"`
}

// DeviceCountResult 是设备在线统计要求的数量响应。
type DeviceCountResult struct {
	TotalCount   int64 `json:"totalCount"`
	OnlineCount  int64 `json:"onlineCount"`
	OfflineCount int64 `json:"offlineCount"`
}

// PlaceDeviceCount 是一个真实区域关联的设备数量。
type PlaceDeviceCount struct {
	PlaceName string `json:"placeName"`
	DevCount  int64  `json:"devCount"`
}

// PlaceDeviceResult 是区域设备统计卡片要求的响应。
type PlaceDeviceResult struct {
	TotalDevCount      int64              `json:"totalDevCount"`
	KeyPlaceDevCount   int64              `json:"keyPlaceDevCount"`
	KeyPlaceDevPercent float64            `json:"keyPlaceDevPercent"`
	PlaceDevList       []PlaceDeviceCount `json:"placeDevList"`
}

// AlarmVideo 是最后报警视频播放器需要的真实设备引用。
type AlarmVideo struct {
	DeviceUUID string `json:"deviceUuid,omitempty"`
	DeviceName string `json:"deviceName,omitempty"`
	DeviceIP   string `json:"deviceIp,omitempty"`
}

// MachineStatusRecord 是采煤机真实启停变化记录。
type MachineStatusRecord struct {
	UUID       string `json:"uuid"`
	Status     string `json:"status"`
	CreateTime string `json:"createTime"`
}

// MachineStatusResult 是信息列表使用的分页结果。
type MachineStatusResult struct {
	Total int64                 `json:"total"`
	List  []MachineStatusRecord `json:"list"`
}

// PageFilter 是机器状态记录的分页条件。
type PageFilter struct {
	Page     int
	PageSize int
}
