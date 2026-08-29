// Package live 实现原VMS公开的/live控制协议和ZLMediaKit会话生命周期。
package live

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var (
	ErrInvalidParameter = errors.New("invalid live parameter")
	ErrSourceNotFound   = errors.New("device source not found")
	ErrAnalysisNotFound = errors.New("analysis model not found")
	ErrSessionConflict  = errors.New("live session conflict")
	ErrSessionNotFound  = errors.New("live session not found")
	ErrMediaUnavailable = errors.New("media controller unavailable")
	ErrMediaStart       = errors.New("media session start failed")
)

// Identifier 同时兼容原Swagger数字deviceId和实际数据库字符串deviceId。
type Identifier string

// UnmarshalJSON 接受JSON字符串或数字，但拒绝对象、数组和空值。
func (i *Identifier) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		*i = ""
		return nil
	}
	if data[0] == '"' {
		var value string
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		*i = Identifier(strings.TrimSpace(value))
		return nil
	}
	var number json.Number
	if err := json.Unmarshal(data, &number); err != nil {
		return fmt.Errorf("deviceId must be string or number")
	}
	*i = Identifier(number.String())
	return nil
}

// LiveRequest 兼容原二进制字段和旧Swagger的subtype整数写法。
type LiveRequest struct {
	DeviceID      Identifier `json:"deviceId"`
	UUID          string     `json:"uuid"`
	IP            string     `json:"ip"`
	Port          int        `json:"port"`
	UserName      string     `json:"userName"`
	Password      string     `json:"password"`
	Manufacturer  string     `json:"manufacturer"`
	DeviceType    string     `json:"deviceType"`
	ChannelID     int        `json:"channelId"`
	SubType       string     `json:"subType"`
	LegacySubType *int       `json:"subtype"`
	PushModel     string     `json:"pushModel"`
	SourceURL     string     `json:"sourceUrl"`
}

// NormalizeVideo 严格校验当前原程序POST /vms/video使用的设备直连参数。
func (r *LiveRequest) NormalizeVideo() error {
	r.normalizeCommon()
	if r.LegacySubType != nil || r.UUID == "" || r.IP == "" || r.Port < 1 || r.Port > 65535 || r.UserName == "" || r.Password == "" || r.ChannelID < 0 {
		return ErrInvalidParameter
	}
	switch r.Manufacturer {
	case "hk", "dh":
	default:
		return ErrInvalidParameter
	}
	switch r.DeviceType {
	case "ipc", "nvr":
	default:
		return ErrInvalidParameter
	}
	if (r.SubType != "main" && r.SubType != "sub") || (r.PushModel != "lan" && r.PushModel != "wan") {
		return ErrInvalidParameter
	}
	return nil
}

// Normalize 填充原接口的可选默认值并统一主辅码流表示。
func (r *LiveRequest) Normalize() error {
	r.normalizeCommon()
	if r.SubType == "" && r.LegacySubType != nil {
		switch *r.LegacySubType {
		case 0:
			r.SubType = "main"
		case 1:
			r.SubType = "sub"
		}
	}
	if r.ChannelID == 0 {
		r.ChannelID = 1
	}
	if r.PushModel == "" {
		r.PushModel = "lan"
	}
	if string(r.DeviceID) == "" || r.ChannelID < 1 || (r.SubType != "main" && r.SubType != "sub") || (r.PushModel != "lan" && r.PushModel != "wan") {
		return ErrInvalidParameter
	}
	return nil
}

// normalizeCommon 统一清理请求文本，避免空格和大小写造成会话重复。
func (r *LiveRequest) normalizeCommon() {
	r.UUID = strings.TrimSpace(r.UUID)
	r.DeviceID = Identifier(strings.TrimSpace(string(r.DeviceID)))
	r.IP = strings.TrimSpace(r.IP)
	r.UserName = strings.TrimSpace(r.UserName)
	r.Password = strings.TrimSpace(r.Password)
	r.Manufacturer = strings.ToLower(strings.TrimSpace(r.Manufacturer))
	r.DeviceType = strings.ToLower(strings.TrimSpace(r.DeviceType))
	r.SubType = strings.ToLower(strings.TrimSpace(r.SubType))
	r.PushModel = strings.ToLower(strings.TrimSpace(r.PushModel))
	r.SourceURL = strings.TrimSpace(r.SourceURL)
	if r.PushModel == "" {
		r.PushModel = "lan"
	}
}

// Identity 返回流名称使用的稳定设备标识，优先保持webMims传入的UUID。
func (r LiveRequest) Identity() string {
	if r.UUID != "" {
		return r.UUID
	}
	return string(r.DeviceID)
}

// StreamName 恢复原系统sub-lan--UUID格式的流名称。
func (r LiveRequest) StreamName() string {
	return r.SubType + "-" + r.PushModel + "--" + sanitizeStreamPart(r.Identity())
}

// SessionKey 使用设备、通道、码流、网络和分析模型区分进程。
func (r LiveRequest) SessionKey(aiModel string) string {
	return strings.Join([]string{r.Identity(), strconv.Itoa(r.ChannelID), r.SubType, r.PushModel, strings.TrimSpace(aiModel)}, "|")
}

// LiveResponse 与webMims最终返回给Vue的三个播放字段保持一致。
type LiveResponse struct {
	URL           string `json:"url"`
	HTTPFLV       string `json:"httpFlv"`
	HLS           string `json:"hls"`
	InputRTSPURL  string `json:"inputRtspUrl,omitempty"`
	OutputRTSPURL string `json:"outputRtspUrl,omitempty"`
}

// AnalysisRequest 保持原公开字段；Analysis填写受控模型名称。
type AnalysisRequest struct {
	LiveRequest
	Analysis string `json:"analysis"`
}

// UnmarshalJSON 保证嵌入LiveRequest时仍能读取全部原始字段。
func (r *AnalysisRequest) UnmarshalJSON(data []byte) error {
	type rawAnalysisRequest struct {
		DeviceID      Identifier `json:"deviceId"`
		UUID          string     `json:"uuid"`
		IP            string     `json:"ip"`
		Port          int        `json:"port"`
		UserName      string     `json:"userName"`
		Password      string     `json:"password"`
		Manufacturer  string     `json:"manufacturer"`
		DeviceType    string     `json:"deviceType"`
		ChannelID     int        `json:"channelId"`
		SubType       string     `json:"subType"`
		LegacySubType *int       `json:"subtype"`
		PushModel     string     `json:"pushModel"`
		SourceURL     string     `json:"sourceUrl"`
		Analysis      string     `json:"analysis"`
	}
	var raw rawAnalysisRequest
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	r.LiveRequest = LiveRequest{DeviceID: raw.DeviceID, UUID: raw.UUID, IP: raw.IP, Port: raw.Port, UserName: raw.UserName, Password: raw.Password, Manufacturer: raw.Manufacturer, DeviceType: raw.DeviceType, ChannelID: raw.ChannelID, SubType: raw.SubType, LegacySubType: raw.LegacySubType, PushModel: raw.PushModel, SourceURL: raw.SourceURL}
	r.Analysis = strings.TrimSpace(raw.Analysis)
	return nil
}

// ErrorResponse 是复现服务稳定的错误响应；原包未公开错误JSON Schema。
type ErrorResponse struct {
	Code string `json:"code"`
	Msg  string `json:"msg"`
}

// sanitizeStreamPart 防止设备标识形成媒体路径穿越或非法分隔符。
func sanitizeStreamPart(value string) string {
	var builder strings.Builder
	for _, char := range value {
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9') || char == '-' || char == '_' {
			builder.WriteRune(char)
		} else {
			builder.WriteByte('_')
		}
	}
	return builder.String()
}
