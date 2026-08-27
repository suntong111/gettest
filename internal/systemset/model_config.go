package systemset

// HeadTailConfig 表示机头机尾相机单例配置。
type HeadTailConfig struct {
	UUID           string `json:"uuid"`
	HeadDeviceUUID string `json:"headDeviceUuid"`
	HeadSubType    string `json:"headSubType"`
	HeadDeviceIP   string `json:"headDeviceIp"`
	TailDeviceUUID string `json:"tailDeviceUuid"`
	TailSubType    string `json:"tailSubType"`
	TailDeviceIP   string `json:"tailDeviceIp"`
	PollInterval   int    `json:"pollInterval"`
}

// HeadDeviceIP 和 TailDeviceIP 从设备表关联得到，不在配置表中重复保存。

// PositionSwitchConfig 表示相机定位开关单例配置。
type PositionSwitchConfig struct {
	UUID               string `json:"uuid"`
	PositionListenPort int    `json:"positionListenPort"`
	AutoSwitch         int    `json:"autoSwitch"`
	FreePreset         int    `json:"freePreset"`
	WorkingDirection   int    `json:"workingDirection"`
	BackSpragEnable    int    `json:"backSpragEnable"`
}

// CompanyInfo 表示企业信息单例配置。
type CompanyInfo struct {
	UUID     string `json:"uuid"`
	Name     string `json:"name"`
	Address  string `json:"address"`
	Code     string `json:"code"`
	Person   string `json:"person"`
	Overview string `json:"overview"`
}
