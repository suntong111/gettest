package task

import (
	"errors"
	"strings"

	"webmims-ai-server/internal/algorithm"
)

var ErrInvalidAlgorithmStartData = errors.New("AI启动请求组装数据无效")

// BuildAlgorithmStartRequest 按旧WebMims POST /vms/video规则组装服务器AI启动请求。
// 该纯方法不发送HTTP；NVR存在时将NVR地址、密码和通道覆盖到统一的ip/password/channelId字段。
func BuildAlgorithmStartRequest(detail Detail, algorithmMapping map[string]string) (algorithm.StartRequest, error) {
	if !validAlgorithmDetail(detail) {
		return algorithm.StartRequest{}, ErrInvalidAlgorithmStartData
	}
	algorithmCode, err := algorithm.ResolveCode(algorithmMapping, detail.JobType)
	if err != nil {
		return algorithm.StartRequest{}, ErrInvalidAlgorithmStartData
	}
	wsPort, err := algorithm.BuildMIMSResultWSPort(detail.Device.ChannelNum)
	if err != nil {
		return algorithm.StartRequest{}, ErrInvalidAlgorithmStartData
	}
	ip, password, channelID := resolveMIMSSource(detail.Device)
	request := algorithm.StartRequest{
		UUID:         strings.TrimSpace(detail.DeviceUUID),
		IP:           ip,
		Port:         detail.Device.Port,
		Username:     detail.Device.UserName,
		Password:     password,
		Manufacturer: detail.Device.Manufacturer,
		SubType:      "sub",
		ChannelID:    channelID,
		PushModel:    "lan",
		Analysis:     strings.TrimSpace(algorithmCode),
		DeviceType:   detail.Device.DeviceType,
		WSPort:       wsPort,
	}
	if err := request.Validate(); err != nil {
		return algorithm.StartRequest{}, ErrInvalidAlgorithmStartData
	}
	return request, nil
}

// BuildAlgorithmStopRequest 按旧WebMims DELETE /vms/video规则组装服务器AI停止请求。
func BuildAlgorithmStopRequest(detail Detail, algorithmMapping map[string]string) (algorithm.StopRequest, error) {
	if !validAlgorithmDetail(detail) {
		return algorithm.StopRequest{}, ErrInvalidAlgorithmStartData
	}
	algorithmCode, err := algorithm.ResolveCode(algorithmMapping, detail.JobType)
	if err != nil {
		return algorithm.StopRequest{}, ErrInvalidAlgorithmStartData
	}
	_, _, channelID := resolveMIMSSource(detail.Device)
	request := algorithm.StopRequest{UUID: strings.TrimSpace(detail.DeviceUUID), SubType: "sub", ChannelID: channelID, PushModel: "lan", Analysis: algorithmCode}
	if err := request.Validate(); err != nil {
		return algorithm.StopRequest{}, ErrInvalidAlgorithmStartData
	}
	return request, nil
}

// validAlgorithmDetail 校验行为任务和设备记录仍指向同一摄像机。
func validAlgorithmDetail(detail Detail) bool {
	return strings.TrimSpace(detail.JobID) != "" && strings.TrimSpace(detail.DeviceUUID) != "" &&
		(strings.TrimSpace(detail.Device.UUID) == "" || strings.TrimSpace(detail.Device.UUID) == strings.TrimSpace(detail.DeviceUUID))
}

// resolveMIMSSource 复刻旧video_model.go的直连、大华和NVR字段覆盖规则。
func resolveMIMSSource(device Device) (ip, password string, channelID int) {
	ip, password = device.IP, device.Password
	if device.NVRIP != "" {
		return device.NVRIP, device.NVRPassword, device.NVRChannel
	}
	if device.Manufacturer == "dh" {
		channelID = 1
	}
	return ip, password, channelID
}
