// Package screenvideo 是 /webMims/screen/video 独立的 MVC 模块。
package screenvideo

import "errors"

var (
	// ErrInvalidParameter 表示视频窗口参数不符合现有前端和数据库约束。
	ErrInvalidParameter = errors.New("invalid screen video parameter")
	// ErrNotFound 表示指定的视频窗口配置不存在。
	ErrNotFound = errors.New("screen video not found")
	// ErrDeviceNotFound 表示配置引用的设备 UUID 不存在。
	ErrDeviceNotFound = errors.New("screen video device not found")
	// ErrChannelConflict 表示同一大屏类型中已经配置了相同通道号。
	ErrChannelConflict = errors.New("screen video channel conflict")
)
