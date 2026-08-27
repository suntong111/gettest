package systemset

// DevicePosition 表示位置编号与摄像头 IP 的对应关系。
type DevicePosition struct {
	UUID     string `json:"uuid"`
	Position int    `json:"position"`
	DeviceIP string `json:"deviceIp"`
}

// PositionAnalysis 表示位置编号与分析设备编号的对应关系。
type PositionAnalysis struct {
	UUID     string `json:"uuid"`
	Position int    `json:"position"`
	DeviceID string `json:"deviceId"`
}

// StandbyIP 表示一组主备摄像机连接参数。
type StandbyIP struct {
	UUID       string `json:"uuid"`
	IP1        string `json:"ip1"`
	IP2        string `json:"ip2"`
	OnvifPort1 int    `json:"onvifPort1"`
	OnvifPort2 int    `json:"onvifPort2"`
	SDKPort1   int    `json:"sdkPort1"`
	SDKPort2   int    `json:"sdkPort2"`
	RTSPPort1  int    `json:"rtspPort1"`
	RTSPPort2  int    `json:"rtspPort2"`
	RTSPURL1   string `json:"rtspUrl1"`
	RTSPURL2   string `json:"rtspUrl2"`
	Active     int    `json:"active"`
}

// VoiceFile 表示磁盘中一个真实存在的 PCM 广播文件。
type VoiceFile struct {
	FileName string `json:"fileName"`
	Desc     string `json:"desc"`
}

// GenericRow 保存设备关联 Excel 中数据库列名到值的完整映射。
type GenericRow map[string]any
