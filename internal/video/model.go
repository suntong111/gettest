// Package video 是 POST /webMims/video 独立的视频点播 MVC 模块。
package video

import "errors"

var (
	ErrInvalidParameter  = errors.New("invalid video parameter")
	ErrDeviceNotFound    = errors.New("device not found")
	ErrSourceUnavailable = errors.New("device video source unavailable")
	ErrVMSNotConfigured  = errors.New("vms endpoint not configured")
	ErrVMSRequest        = errors.New("vms video request failed")
	ErrVMSResponse       = errors.New("invalid vms video response")
)

// PlayRequest 是前端发给视频点播接口的命令模型。
type PlayRequest struct {
	Cmd       string `json:"cmd" binding:"required"`
	SubType   string `json:"subType" binding:"required"`
	PushModel string `json:"pushModel" binding:"required"`
	UUID      string `json:"uuid" binding:"required"`
}

// PlayResponse 严格保持Vue播放器需要的三个播放字段。
type PlayResponse struct {
	RTMP    string `json:"rtmp"`
	HTTPFLV string `json:"httpFlv"`
	HLS     string `json:"hls"`
}

// Device 保存原webMims调用VMS所需的真实数据库设备字段。
type Device struct {
	UUID         string
	IP           string
	Port         int
	UserName     string
	Password     string
	DeviceType   string
	Manufacturer string
	VMSURL       string
	ChannelNum   int
	NVRIP        string
	NVRPassword  string
	NVRChannel   int
}

// VMSVideoRequest 是原运行程序POST /vms/video的真实请求模型。
type VMSVideoRequest struct {
	UUID         string `json:"uuid"`
	IP           string `json:"ip"`
	Port         int    `json:"port"`
	UserName     string `json:"userName"`
	Password     string `json:"password"`
	Manufacturer string `json:"manufacturer"`
	SubType      string `json:"subType"`
	ChannelID    int    `json:"channelId"`
	PushModel    string `json:"pushModel"`
	DeviceType   string `json:"deviceType"`
}

// VMSVideoResponse 是独立VMS返回的原始播放地址，url字段表示RTMP。
type VMSVideoResponse struct {
	URL     string `json:"url"`
	HTTPFLV string `json:"httpFlv"`
	HLS     string `json:"hls"`
}
