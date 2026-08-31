// Package ptz 是 POST /webMims/ptz 独立的 ONVIF 云台控制 MVC 模块。
package ptz

import "errors"

var (
	ErrInvalidParameter     = errors.New("invalid ptz parameter")
	ErrDeviceNotFound       = errors.New("ptz device not found")
	ErrUnsupportedDevice    = errors.New("device does not use onvif")
	ErrConnectionMissing    = errors.New("onvif connection is incomplete")
	ErrProfileUnavailable   = errors.New("onvif media profile is unavailable")
	ErrAuxiliaryUnsupported = errors.New("onvif auxiliary command is unsupported")
	ErrONVIFRequest         = errors.New("onvif request failed")
)

// MoveRequest 表示前端按下或松开云台按钮时提交的参数。
type MoveRequest struct {
	UUID  string `json:"uuid" binding:"required"`
	Cmd   string `json:"cmd" binding:"required"`
	Step  bool   `json:"step"`
	Speed int    `json:"speed" binding:"required"`
	Stop  bool   `json:"stop"`
}

// DeviceConnection 表示从现有设备表读取的 ONVIF 连接信息。
type DeviceConnection struct {
	UUID         string
	ProtocolType string
	Manufacturer string
	IP           string
	Port         int
	UserName     string
	Password     string
}

// Velocity 表示转换后的 ONVIF 云台三轴速度。
type Velocity struct {
	Pan  float64
	Tilt float64
	Zoom float64
}

// MoveResult 表示业务日志所需的真实设备和动作结果，不向前端泄露连接凭据。
type MoveResult struct {
	Device DeviceConnection
	Speed  float64
}

// PresetData 表示从摄像机实时读取的原始ONVIF预置位，供独立preset模块复用。
type PresetData struct {
	Token string
	Name  string
	Pan   float64
	Tilt  float64
}
