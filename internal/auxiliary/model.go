// Package auxiliary 是POST /webMims/auxiliary独立的ONVIF辅助控制MVC模块。
package auxiliary

import "errors"

var (
	ErrInvalidParameter     = errors.New("invalid auxiliary parameter")
	ErrDeviceNotFound       = errors.New("auxiliary device not found")
	ErrUnsupportedDevice    = errors.New("device does not use onvif")
	ErrConnectionMissing    = errors.New("onvif connection is incomplete")
	ErrAuxiliaryUnsupported = errors.New("camera auxiliary command is unsupported")
	ErrONVIFRequest         = errors.New("onvif auxiliary request failed")
)

// CommandRequest 表示现有Vue控制雨刷或灯光时提交的参数。
type CommandRequest struct {
	UUID string `json:"uuid" binding:"required"`
	Cmd  string `json:"cmd" binding:"required"`
}

// DeviceConnection 表示从现有设备表读取的ONVIF连接信息。
type DeviceConnection struct {
	UUID         string
	ProtocolType string
	Manufacturer string
	IP           string
	Port         int
	UserName     string
	Password     string
}

// CommandResult 保存辅助动作日志需要的真实厂家，不向前端泄露连接信息。
type CommandResult struct {
	Manufacturer string
}
