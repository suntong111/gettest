package video

import (
	"context"
	"strings"
)

// DeviceFinder 定义视频业务层需要的设备查询能力。
type DeviceFinder interface {
	FindDevice(ctx context.Context, uuid string) (Device, error)
}

// VMSOpener 定义独立VMS点播能力，便于业务测试且不伪造生产响应。
type VMSOpener interface {
	Open(ctx context.Context, endpoint string, payload VMSVideoRequest) (VMSVideoResponse, error)
}

// Logic 负责参数校验、设备字段映射和独立VMS点播编排。
type Logic struct {
	repo DeviceFinder
	vms  VMSOpener
}

// NewLogic 创建视频点播业务层。
func NewLogic(repo DeviceFinder, vms VMSOpener) *Logic {
	return &Logic{repo: repo, vms: vms}
}

// Play 校验前端请求、查询真实设备，并按原webMims协议调用独立VMS。
func (l *Logic) Play(ctx context.Context, request PlayRequest) (PlayResponse, Device, string, error) {
	request.Cmd = strings.TrimSpace(request.Cmd)
	request.SubType = strings.TrimSpace(request.SubType)
	request.PushModel = strings.TrimSpace(request.PushModel)
	request.UUID = strings.TrimSpace(request.UUID)
	if request.Cmd != "play" || !oneOf(request.SubType, "sub", "main") || !oneOf(request.PushModel, "lan", "wan") || request.UUID == "" {
		return PlayResponse{}, Device{}, "", ErrInvalidParameter
	}
	device, err := l.repo.FindDevice(ctx, request.UUID)
	if err != nil {
		return PlayResponse{}, Device{}, "", err
	}
	streamName := request.SubType + "-" + request.PushModel + "--" + request.UUID
	vmsRequest, err := buildVMSRequest(device, request)
	if err != nil {
		return PlayResponse{}, device, streamName, err
	}
	result, err := l.vms.Open(ctx, device.VMSURL, vmsRequest)
	if err != nil {
		return PlayResponse{}, device, streamName, err
	}
	return PlayResponse{
		RTMP: result.URL, HTTPFLV: result.HTTPFLV, HLS: result.HLS,
	}, device, streamName, nil
}

// buildVMSRequest 恢复原webMims把设备表字段转换成PostVideoReq的规则。
func buildVMSRequest(device Device, request PlayRequest) (VMSVideoRequest, error) {
	ip := strings.TrimSpace(device.IP)
	password := device.Password
	deviceType := strings.ToLower(strings.TrimSpace(device.DeviceType))
	channelID := 0
	if device.NVRIP != "" {
		ip = strings.TrimSpace(device.NVRIP)
		deviceType = "nvr"
		if device.NVRPassword != "" {
			password = device.NVRPassword
		}
		if device.NVRChannel > 0 {
			channelID = device.NVRChannel
		}
	}
	manufacturer := normalizeManufacturer(device.Manufacturer)
	if ip == "" || device.Port < 1 || device.Port > 65535 || strings.TrimSpace(device.UserName) == "" || password == "" || manufacturer == "" || !oneOf(deviceType, "ipc", "nvr") {
		return VMSVideoRequest{}, ErrSourceUnavailable
	}
	return VMSVideoRequest{UUID: device.UUID, IP: ip, Port: device.Port, UserName: device.UserName, Password: password, Manufacturer: manufacturer, SubType: request.SubType, ChannelID: channelID, PushModel: request.PushModel, DeviceType: deviceType}, nil
}

// normalizeManufacturer 把数据库历史厂家别名归一化为原VMS接受的hk或dh。
func normalizeManufacturer(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "hk", "hik", "hikvision":
		return "hk"
	case "dh", "dahua":
		return "dh"
	default:
		return ""
	}
}

// oneOf 判断参数是否在支持值集合中。
func oneOf(value string, allowed ...string) bool {
	for _, item := range allowed {
		if value == item {
			return true
		}
	}
	return false
}
