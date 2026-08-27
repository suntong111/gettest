package preset

import (
	"context"
	"errors"

	"webmims-api/internal/ptz"
)

// Controller 抽象预置位读取和转到能力，便于业务测试以及后期增加厂家私有SDK适配器。
type Controller interface {
	GetPresets(ctx context.Context, device DeviceConnection) ([]RawPreset, error)
	GotoPreset(ctx context.Context, device DeviceConnection, presetToken string) error
}

// ONVIFReaderAdapter 把preset模型适配到已完成的PTZ ONVIF Client并复用其认证会话。
type ONVIFReaderAdapter struct{ client ptz.PresetController }

// NewONVIFReaderAdapter 创建共享PTZ Client的预置位读取适配器。
func NewONVIFReaderAdapter(client ptz.PresetController) *ONVIFReaderAdapter {
	return &ONVIFReaderAdapter{client: client}
}

// GotoPreset 调用共享PTZ Client转到真实PresetToken并归一化底层错误。
func (a *ONVIFReaderAdapter) GotoPreset(ctx context.Context, device DeviceConnection, presetToken string) error {
	err := a.client.GotoPreset(ctx, ptz.DeviceConnection{
		UUID: device.UUID, ProtocolType: device.ProtocolType, Manufacturer: device.Manufacturer,
		IP: device.IP, Port: device.Port, UserName: device.UserName, Password: device.Password,
	}, presetToken)
	if err == nil {
		return nil
	}
	if errors.Is(err, ptz.ErrProfileUnavailable) {
		return ErrProfileUnavailable
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return context.DeadlineExceeded
	}
	return ErrGotoPresetRequest
}

// GetPresets 调用摄像机GetPresets并隔离两个MVC模块的模型类型。
func (a *ONVIFReaderAdapter) GetPresets(ctx context.Context, device DeviceConnection) ([]RawPreset, error) {
	items, err := a.client.GetPresets(ctx, ptz.DeviceConnection{
		UUID: device.UUID, ProtocolType: device.ProtocolType, Manufacturer: device.Manufacturer,
		IP: device.IP, Port: device.Port, UserName: device.UserName, Password: device.Password,
	})
	if err != nil {
		switch {
		case errors.Is(err, ptz.ErrProfileUnavailable):
			return nil, ErrProfileUnavailable
		case errors.Is(err, context.DeadlineExceeded):
			return nil, context.DeadlineExceeded
		default:
			// 下层依赖错误可能包含摄像机端点；接口日志只记录归一化错误，避免泄露设备网络信息。
			return nil, ErrONVIFRequest
		}
	}
	result := make([]RawPreset, 0, len(items))
	for _, item := range items {
		result = append(result, RawPreset{Token: item.Token, Name: item.Name, Pan: item.Pan, Tilt: item.Tilt})
	}
	return result, nil
}
