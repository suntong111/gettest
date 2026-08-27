package screenvideo

import (
	"context"
	"strings"
	"unicode/utf8"
)

// Logic 负责分页、字段、设备关联、通道唯一性和批量替换规则。
type Logic struct{ repo *Repository }

// NewLogic 创建大屏视频业务层。
func NewLogic(repo *Repository) *Logic { return &Logic{repo: repo} }

// ListVideos 标准化分页和 screenType 后返回对应页面的窗口配置。
func (l *Logic) ListVideos(ctx context.Context, filter ListFilter) (int, []Video, error) {
	filter.ScreenType = strings.TrimSpace(filter.ScreenType)
	if filter.Page == 0 {
		filter.Page = 1
	}
	if filter.PageSize == 0 {
		filter.PageSize = 16
	}
	if filter.Page < 1 || filter.PageSize < 1 || filter.PageSize > 10000 || utf8.RuneCountInString(filter.ScreenType) > 64 {
		return 0, nil, ErrInvalidParameter
	}
	return l.repo.ListVideos(ctx, filter)
}

// CreateVideo 校验设备和通道后新增单个窗口配置。
func (l *Logic) CreateVideo(ctx context.Context, input CreateInput) (string, error) {
	normalizeCreate(&input)
	if !validVideo(input.DeviceUUID, input.ChannelID, input.SubType, input.ScreenType) {
		return "", ErrInvalidParameter
	}
	if err := l.ensureDevice(ctx, input.DeviceUUID); err != nil {
		return "", err
	}
	occupied, err := l.repo.ChannelOccupied(ctx, input.ScreenType, input.ChannelID, "")
	if err != nil {
		return "", err
	}
	if occupied {
		return "", ErrChannelConflict
	}
	return l.repo.CreateVideo(ctx, input)
}

// UpdateVideo 校验 UUID、页面归属、设备和通道后修改窗口配置。
func (l *Logic) UpdateVideo(ctx context.Context, input UpdateInput) (string, error) {
	input.UUID = strings.TrimSpace(input.UUID)
	input.DeviceUUID = strings.TrimSpace(input.DeviceUUID)
	input.SubType = strings.TrimSpace(input.SubType)
	input.ScreenType = strings.TrimSpace(input.ScreenType)
	if input.UUID == "" || !validVideo(input.DeviceUUID, input.ChannelID, input.SubType, input.ScreenType) {
		return "", ErrInvalidParameter
	}
	existing, err := l.repo.FindVideo(ctx, input.UUID)
	if err != nil {
		return "", err
	}
	if existing.ScreenType != input.ScreenType {
		return "", ErrInvalidParameter
	}
	if err := l.ensureDevice(ctx, input.DeviceUUID); err != nil {
		return "", err
	}
	occupied, err := l.repo.ChannelOccupied(ctx, input.ScreenType, input.ChannelID, input.UUID)
	if err != nil {
		return "", err
	}
	if occupied {
		return "", ErrChannelConflict
	}
	return input.UUID, l.repo.UpdateVideo(ctx, input)
}

// DeleteVideo 校验 UUID 后删除单个窗口配置。
func (l *Logic) DeleteVideo(ctx context.Context, uuid string) error {
	uuid = strings.TrimSpace(uuid)
	if uuid == "" {
		return ErrInvalidParameter
	}
	return l.repo.DeleteVideo(ctx, uuid)
}

// ReplaceVideos 校验整批数据后原子替换一个大屏类型的全部窗口配置。
func (l *Logic) ReplaceVideos(ctx context.Context, input BatchInput) error {
	input.SubType = strings.TrimSpace(input.SubType)
	input.ScreenType = strings.TrimSpace(input.ScreenType)
	if !validSubType(input.SubType) || utf8.RuneCountInString(input.ScreenType) > 64 || len(input.ScreenVideoList) > 10000 {
		return ErrInvalidParameter
	}
	channels := make(map[int]struct{}, len(input.ScreenVideoList))
	for index := range input.ScreenVideoList {
		item := &input.ScreenVideoList[index]
		item.DeviceUUID = strings.TrimSpace(item.DeviceUUID)
		if !validVideo(item.DeviceUUID, item.ChannelID, input.SubType, input.ScreenType) {
			return ErrInvalidParameter
		}
		if _, duplicated := channels[item.ChannelID]; duplicated {
			return ErrChannelConflict
		}
		channels[item.ChannelID] = struct{}{}
		if err := l.ensureDevice(ctx, item.DeviceUUID); err != nil {
			return err
		}
	}
	return l.repo.ReplaceVideos(ctx, input)
}

// ensureDevice 要求设备 UUID 在真实设备表中存在，但不强制设备当前在线。
func (l *Logic) ensureDevice(ctx context.Context, deviceUUID string) error {
	exists, err := l.repo.DeviceExists(ctx, deviceUUID)
	if err != nil {
		return err
	}
	if !exists {
		return ErrDeviceNotFound
	}
	return nil
}

// normalizeCreate 去除新增参数两端的无意义空白。
func normalizeCreate(input *CreateInput) {
	input.DeviceUUID = strings.TrimSpace(input.DeviceUUID)
	input.SubType = strings.TrimSpace(input.SubType)
	input.ScreenType = strings.TrimSpace(input.ScreenType)
}

// validVideo 按数据库长度和播放器支持范围校验一条窗口配置。
func validVideo(deviceUUID string, channelID int, subType, screenType string) bool {
	return deviceUUID != "" && utf8.RuneCountInString(deviceUUID) <= 64 && channelID >= 1 && channelID <= 10000 && validSubType(subType) && utf8.RuneCountInString(screenType) <= 64
}

// validSubType 只接受现有点播接口能够处理的主码流和子码流值。
func validSubType(subType string) bool { return subType == "main" || subType == "sub" }
