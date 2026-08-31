package auxiliary

import (
	"context"
	"errors"

	"webmims-api/internal/ptz"
)

// Commander 抽象ONVIF辅助命令能力，便于业务测试以及后期增加厂家适配器。
type Commander interface {
	SendAuxiliaryCommand(ctx context.Context, device DeviceConnection, command string) error
}

// ONVIFCommanderAdapter 将auxiliary模型适配到共享PTZ ONVIF Client。
type ONVIFCommanderAdapter struct{ client ptz.AuxiliaryCommander }

// NewONVIFCommanderAdapter 创建共享ONVIF Client的辅助命令适配器。
func NewONVIFCommanderAdapter(client ptz.AuxiliaryCommander) *ONVIFCommanderAdapter {
	return &ONVIFCommanderAdapter{client: client}
}

// SendAuxiliaryCommand 调用原程序使用的Device.SendAuxiliaryCommand并归一化底层错误。
func (a *ONVIFCommanderAdapter) SendAuxiliaryCommand(ctx context.Context, device DeviceConnection, command string) error {
	err := a.client.SendAuxiliaryCommand(ctx, ptz.DeviceConnection{
		UUID: device.UUID, ProtocolType: device.ProtocolType, Manufacturer: device.Manufacturer,
		IP: device.IP, Port: device.Port, UserName: device.UserName, Password: device.Password,
	}, command)
	if err == nil {
		return nil
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return context.DeadlineExceeded
	}
	if errors.Is(err, ptz.ErrAuxiliaryUnsupported) {
		return ErrAuxiliaryUnsupported
	}
	return ErrONVIFRequest
}
