// Package model 定义 NMM 接口和双 IP 监测使用的数据模型。
package model

// VoiceFile 是原 NMM `/vdm/voicefile` 返回的 PCM 文件元数据。
type VoiceFile struct {
	FileName   string `json:"fileName"`
	Desc       string `json:"desc"`
	CreateTime string `json:"createTime"`
}

// Device 是前端传给语音兼容接口的设备连接参数。
// Manufactor 保留原程序和前端的历史拼写，不能改成 manufacturer。
type Device struct {
	IP         string `json:"ip"`
	Port       int    `json:"port"`
	Username   string `json:"username"`
	Password   string `json:"password"`
	Manufactor string `json:"manufactor"`
	Channel    int    `json:"chn"`
}

// PlayVoiceRequest 是 `/vdm/playvoice` 请求结构。
type PlayVoiceRequest struct {
	Method   string   `json:"method"`
	Device   []Device `json:"device"`
	FileName string   `json:"fileName"`
	Loop     int      `json:"loop"`
}

// StandbyIP 是 `s_mims_standby_ip` 中 NMM 需要监测的最小字段集合。
type StandbyIP struct {
	UUID   string
	IP1    string
	IP2    string
	Active int
}
