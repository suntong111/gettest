// Package algorithm 定义ai-server与算法部门适配器之间的稳定内部合同。
// 启停和响应字段沿用旧MIMS可证实名称；AI部门尚未提供的URL、HTTP方法、鉴权和paasId取值不在本包猜测。
package algorithm

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"strings"
)

const mimsWSBasePort = 82

var (
	ErrInvalidStartRequest = errors.New("AI启动参数无效")
	ErrInvalidStopRequest  = errors.New("AI停止参数无效")
	ErrInvalidChannelNum   = errors.New("AI结果通道号无效")
)

// Client 是服务器算法适配器必须实现的最小能力。
// 后续HTTP adapter负责把这里的字段转换为AI部门正式协议。
type Client interface {
	Start(ctx context.Context, request StartRequest) (StartResult, error)
	Stop(ctx context.Context, request StopRequest) error
}

// StartRequest 严格保存旧WebMims POST /vms/video已经证实的12个JSON字段。
// 新AI若接替旧VMS/codec取流职责，应由HTTP adapter直接发送这些字段，不再强制先生成ZLM输入RTSP。
type StartRequest struct {
	UUID         string `json:"uuid"`
	IP           string `json:"ip"`
	Port         int    `json:"port"`
	Username     string `json:"username"`
	Password     string `json:"password"`
	Manufacturer string `json:"manufacturer"`
	SubType      string `json:"subType"`
	ChannelID    int    `json:"channelId"`
	PushModel    string `json:"pushModel"`
	Analysis     string `json:"analysis"`
	DeviceType   string `json:"deviceType"`
	WSPort       int    `json:"wsPort"`
}

// Validate 校验旧MIMS启动链已经明确要求的设备、码流、算法和结果端口语义。
// 用户名、密码、厂家和设备类型即使为空也保留JSON字段，是否允许空值由现场设备和AI合同决定。
func (r StartRequest) Validate() error {
	if strings.TrimSpace(r.UUID) == "" || strings.TrimSpace(r.IP) == "" || r.Port < 1 || r.Port > 65535 ||
		!oneOf(r.SubType, "main", "sub") || r.ChannelID < 0 || !oneOf(r.PushModel, "lan", "wan") ||
		strings.TrimSpace(r.Analysis) == "" || r.WSPort < 1 || r.WSPort > 65535 {
		return ErrInvalidStartRequest
	}
	return nil
}

// StartResult 严格对应旧VMS POST /vms/video的三个响应字段。
// TAR和ZIP没有证明AI会返回resultRtspUrl，因此不在合同中保留该猜测字段。
type StartResult struct {
	URL     string `json:"url"`
	HLS     string `json:"hls"`
	HTTPFLV string `json:"httpFlv"`
}

// StopRequest 严格对应旧WebMims DELETE /vms/video使用的五个Query字段。
type StopRequest struct {
	UUID      string `json:"uuid"`
	SubType   string `json:"subType"`
	ChannelID int    `json:"channelId"`
	PushModel string `json:"pushModel"`
	Analysis  string `json:"analysis"`
}

// Validate 校验停止请求能够按旧VMS会话字段定位分析任务。
func (r StopRequest) Validate() error {
	if strings.TrimSpace(r.UUID) == "" || !oneOf(r.SubType, "main", "sub") || r.ChannelID < 0 || !oneOf(r.PushModel, "lan", "wan") || strings.TrimSpace(r.Analysis) == "" {
		return ErrInvalidStopRequest
	}
	return nil
}

// Query 按旧WebMims DELETE /vms/video拼出查询参数；旧接口此处使用小写subtype。
func (r StopRequest) Query() (url.Values, error) {
	if err := r.Validate(); err != nil {
		return nil, err
	}
	return url.Values{
		"uuid":      {r.UUID},
		"subtype":   {r.SubType},
		"channelId": {strconv.Itoa(r.ChannelID)},
		"pushModel": {r.PushModel},
		"analysis":  {r.Analysis},
	}, nil
}

// BuildMIMSResultWSPort 复用MIMS的结果端口规则：82 + channelNum。
func BuildMIMSResultWSPort(channelNum int) (int, error) {
	if channelNum < 0 || channelNum > 65535-mimsWSBasePort {
		return 0, ErrInvalidChannelNum
	}
	return mimsWSBasePort + channelNum, nil
}

// oneOf 判断字符串是否属于旧MIMS已经使用的枚举值。
func oneOf(value string, allowed ...string) bool {
	for _, item := range allowed {
		if value == item {
			return true
		}
	}
	return false
}
