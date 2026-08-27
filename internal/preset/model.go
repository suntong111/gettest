// Package preset 是GET /webMims/preset独立的摄像机预置位查询MVC模块。
package preset

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"
)

var (
	ErrInvalidParameter   = errors.New("invalid preset parameter")
	ErrDeviceNotFound     = errors.New("preset device not found")
	ErrUnsupportedDevice  = errors.New("device does not use onvif")
	ErrConnectionMissing  = errors.New("onvif connection is incomplete")
	ErrProfileUnavailable = errors.New("onvif media profile is unavailable")
	ErrONVIFRequest       = errors.New("onvif preset request failed")
	ErrGotoPresetRequest  = errors.New("onvif goto preset request failed")
	ErrPresetNotFound     = errors.New("preset index not found")
)

// PresetIndex 兼容前端以JSON数字或数字字符串提交预置位编号。
type PresetIndex int

// UnmarshalJSON 将前端的数字或数字字符串解析成同一个预置位编号。
func (i *PresetIndex) UnmarshalJSON(data []byte) error {
	value := bytes.TrimSpace(data)
	if len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"' {
		var text string
		if err := json.Unmarshal(value, &text); err != nil {
			return err
		}
		value = []byte(text)
	}
	number, err := strconv.Atoi(string(value))
	if err != nil {
		return err
	}
	*i = PresetIndex(number)
	return nil
}

// ListQuery 表示前端查询预置位列表时使用的设备UUID和通道。
type ListQuery struct {
	ID      string `form:"id" binding:"required"`
	Channel int    `form:"channel" binding:"required"`
}

// MoveRequest 表示现有Vue转到预置位时提交的完整请求字段。
type MoveRequest struct {
	Channel int         `json:"channel" binding:"required"`
	UUID    string      `json:"uuid" binding:"required"`
	Cmd     string      `json:"cmd" binding:"required"`
	Index   PresetIndex `json:"index" binding:"required"`
	Name    string      `json:"name"`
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

// Item 是完全匹配现有Vue类型的单个预置位响应。
type Item struct {
	Index int     `json:"index"`
	Name  string  `json:"name"`
	PosX  float64 `json:"posX"`
	PosY  float64 `json:"posY"`
	Zoom  int     `json:"zoom"`
}

// ListResponse 是GET /webMims/preset的固定前端响应格式。
type ListResponse struct {
	Total       int    `json:"total"`
	PresetsList []Item `json:"presetsList"`
}

// RawPreset 表示ONVIF Client返回且尚未转换前端字段的真实预置位。
type RawPreset struct {
	Token string
	Name  string
	Pan   float64
	Tilt  float64
}

// ListResult 补充日志所需的设备厂家，同时保持HTTP响应不泄露连接信息。
type ListResult struct {
	Response     ListResponse
	Manufacturer string
}

// MoveResult 保存预置位动作日志需要的真实厂家和前端编号，不向响应泄露设备信息。
type MoveResult struct {
	Manufacturer string
	Index        int
}
