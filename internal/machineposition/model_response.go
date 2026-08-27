package machineposition

// Response 严格对应现有 Vue 首次加载及 WebSocket machinePosition 消息的数据字段。
type Response struct {
	MachinePosition       int    `json:"machinePosition"`
	Direction             int    `json:"direction"`
	MachineStatus         string `json:"machineStatus"`
	SpragPosition         int    `json:"spragPosition"`
	SpragDeviceUUID       string `json:"spragDeviceUuid"`
	SpragDeviceIP         string `json:"spragDeviceIp"`
	SpragDeviceStatus     string `json:"spragDeviceStatus"`
	BackSpragPosition     int    `json:"backSpragPosition"`
	BackSpragDeviceUUID   string `json:"backSpragDeviceUuid"`
	BackSpragDeviceIP     string `json:"backSpragDeviceIp"`
	BackSpragDeviceStatus string `json:"backSpragDeviceStatus"`
	Trace1DeviceUUID      string `json:"trace1DeviceUuid"`
	Trace2DeviceUUID      string `json:"trace2DeviceUuid"`
	Trace3DeviceUUID      string `json:"trace3DeviceUuid"`
	Trace4DeviceUUID      string `json:"trace4DeviceUuid"`
	Chute1DeviceUUID      string `json:"chute1DeviceUuid"`
	Chute2DeviceUUID      string `json:"chute2DeviceUuid"`
	Chute3DeviceUUID      string `json:"chute3DeviceUuid"`
	Chute4DeviceUUID      string `json:"chute4DeviceUuid"`
}
