package auxiliary

import (
	"context"
	"strings"
)

var allowedCommands = map[string]struct{}{
	"tt:Wiper|on":     {},
	"tt:Wiper|off":    {},
	"tt:IRLamper|on":  {},
	"tt:IRLamper|off": {},
}

// Logic 负责参数白名单、设备连接检查和ONVIF辅助命令编排。
type Logic struct {
	repo      *Repository
	commander Commander
}

// NewLogic 创建辅助控制业务层。
func NewLogic(repo *Repository, commander Commander) *Logic {
	return &Logic{repo: repo, commander: commander}
}

// Execute 按现有Vue协议发送雨刷或灯光命令，拒绝任意字符串直通摄像机。
func (l *Logic) Execute(ctx context.Context, request CommandRequest) (CommandResult, error) {
	request.UUID = strings.TrimSpace(request.UUID)
	request.Cmd = strings.TrimSpace(request.Cmd)
	if request.UUID == "" || !isAllowedCommand(request.Cmd) {
		return CommandResult{}, ErrInvalidParameter
	}
	device, err := l.repo.FindConnection(ctx, request.UUID)
	if err != nil {
		return CommandResult{}, err
	}
	device.ProtocolType = strings.ToLower(strings.TrimSpace(device.ProtocolType))
	device.Manufacturer = normalizeManufacturer(device.Manufacturer)
	device.IP = strings.TrimSpace(device.IP)
	device.UserName = strings.TrimSpace(device.UserName)
	result := CommandResult{Manufacturer: device.Manufacturer}
	if device.ProtocolType != "onvif" {
		return result, ErrUnsupportedDevice
	}
	if device.IP == "" || device.Port < 1 || device.Port > 65535 || device.UserName == "" || device.Password == "" {
		return result, ErrConnectionMissing
	}
	return result, l.commander.SendAuxiliaryCommand(ctx, device, request.Cmd)
}

// isAllowedCommand 只允许原程序和现有Vue已经证实的四个辅助命令。
func isAllowedCommand(command string) bool {
	_, exists := allowedCommands[command]
	return exists
}

// normalizeManufacturer 统一设备表中的厂家缩写、全称和历史值。
func normalizeManufacturer(manufacturer string) string {
	switch strings.ToLower(strings.TrimSpace(manufacturer)) {
	case "hk", "hik", "hikvision", "海康":
		return "hk"
	case "dh", "dahua", "大华":
		return "dh"
	case "zn", "佐安":
		return "zn"
	case "rtsp":
		return "rtsp"
	default:
		return "other"
	}
}
