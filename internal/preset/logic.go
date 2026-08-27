package preset

import (
	"context"
	"strconv"
	"strings"
)

// Logic 负责参数校验、设备连接检查、硬件调用和前端字段映射。
type Logic struct {
	repo       *Repository
	controller Controller
}

// NewLogic 创建预置位列表业务层。
func NewLogic(repo *Repository, controller Controller) *Logic {
	return &Logic{repo: repo, controller: controller}
}

// List 实时读取摄像机预置位并转换为前端要求的total和presetsList。
func (l *Logic) List(ctx context.Context, query ListQuery) (ListResult, error) {
	query.ID = strings.TrimSpace(query.ID)
	if query.ID == "" || query.Channel < 1 {
		return ListResult{}, ErrInvalidParameter
	}
	device, err := l.repo.FindConnection(ctx, query.ID)
	if err != nil {
		return ListResult{}, err
	}
	device.ProtocolType = strings.ToLower(strings.TrimSpace(device.ProtocolType))
	device.Manufacturer = normalizeManufacturer(device.Manufacturer)
	device.IP = strings.TrimSpace(device.IP)
	device.UserName = strings.TrimSpace(device.UserName)
	result := ListResult{Manufacturer: device.Manufacturer}
	if device.ProtocolType != "onvif" {
		return result, ErrUnsupportedDevice
	}
	if device.IP == "" || device.Port < 1 || device.Port > 65535 || device.UserName == "" || device.Password == "" {
		return result, ErrConnectionMissing
	}
	raw, err := l.controller.GetPresets(ctx, device)
	if err != nil {
		return result, err
	}
	items := mapPresetItems(raw, query.Channel)
	result.Response = ListResponse{Total: len(items), PresetsList: items}
	return result, nil
}

// MoveToPreset 按现有Vue的cmd=move语义查找真实PresetToken并调用ONVIF GotoPreset。
func (l *Logic) MoveToPreset(ctx context.Context, request MoveRequest) (MoveResult, error) {
	request.UUID = strings.TrimSpace(request.UUID)
	request.Cmd = strings.TrimSpace(request.Cmd)
	index := int(request.Index)
	if request.UUID == "" || request.Channel < 1 || request.Cmd != "move" || index < 1 {
		return MoveResult{Index: index}, ErrInvalidParameter
	}
	device, err := l.repo.FindConnection(ctx, request.UUID)
	if err != nil {
		return MoveResult{Index: index}, err
	}
	device.ProtocolType = strings.ToLower(strings.TrimSpace(device.ProtocolType))
	device.Manufacturer = normalizeManufacturer(device.Manufacturer)
	device.IP = strings.TrimSpace(device.IP)
	device.UserName = strings.TrimSpace(device.UserName)
	result := MoveResult{Manufacturer: device.Manufacturer, Index: index}
	if device.ProtocolType != "onvif" {
		return result, ErrUnsupportedDevice
	}
	if device.IP == "" || device.Port < 1 || device.Port > 65535 || device.UserName == "" || device.Password == "" {
		return result, ErrConnectionMissing
	}
	raw, err := l.controller.GetPresets(ctx, device)
	if err != nil {
		return result, err
	}
	token, found := findPresetToken(raw, request.Channel, index)
	if !found {
		return result, ErrPresetNotFound
	}
	return result, l.controller.GotoPreset(ctx, device, token)
}

// findPresetToken 使用与GET列表完全相同的编号规则，把前端index反向映射到摄像机PresetToken。
func findPresetToken(raw []RawPreset, channel, index int) (string, bool) {
	items := mapPresetItems(raw, channel)
	for position, item := range items {
		if item.Index == index {
			return strings.TrimSpace(raw[position].Token), true
		}
	}
	return "", false
}

// mapPresetItems 保留数字PresetToken；非数字Token按稳定响应顺序生成不冲突的前端编号。
func mapPresetItems(raw []RawPreset, channel int) []Item {
	items := make([]Item, 0, len(raw))
	used := make(map[int]struct{}, len(raw))
	next := 1
	for _, preset := range raw {
		index, err := strconv.Atoi(strings.TrimSpace(preset.Token))
		if err != nil {
			for {
				if _, exists := used[next]; !exists {
					index = next
					break
				}
				next++
			}
		}
		if _, duplicate := used[index]; duplicate {
			for {
				if _, exists := used[next]; !exists {
					index = next
					break
				}
				next++
			}
		}
		used[index] = struct{}{}
		items = append(items, Item{Index: index, Name: preset.Name, PosX: preset.Pan, PosY: preset.Tilt, Zoom: channel})
	}
	return items
}

// normalizeManufacturer 兼容设备表中的厂家缩写、全称和历史值。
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
