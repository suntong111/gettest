package device

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"strconv"
	"strings"
)

// deviceRepository 描述设备业务层需要的数据访问能力。
type deviceRepository interface {
	List(context.Context, ListFilter) (ListResult, error)
	Exists(context.Context, string) (bool, error)
	PlaceExists(context.Context, string) (bool, error)
	HasBehaviorJob(context.Context, string) (bool, error)
	ReferenceCount(context.Context, string) (int, error)
	Create(context.Context, SaveInput) error
	Update(context.Context, SaveInput) error
	Delete(context.Context, string) error
}

// Logic 封装设备管理的参数规则和关联保护。
type Logic struct{ repo deviceRepository }

// NewLogic 创建设备业务逻辑对象。
func NewLogic(repo deviceRepository) *Logic { return &Logic{repo: repo} }

// List 查询设备列表。
func (l *Logic) List(ctx context.Context, filter ListFilter) (ListResult, error) {
	return l.repo.List(ctx, filter)
}

// Create 校验表单并新增设备，暂不因硬件离线而拒绝保存。
func (l *Logic) Create(ctx context.Context, input SaveInput) (string, error) {
	input = normalizeInput(input)
	if err := validateInput(input, false); err != nil {
		return "", err
	}
	placeExists, err := l.repo.PlaceExists(ctx, input.PlaceID)
	if err != nil {
		return "", err
	}
	if !placeExists {
		return "", ErrPlaceMissing
	}
	input.UUID, err = newUUID()
	if err != nil {
		return "", fmt.Errorf("generate device uuid: %w", err)
	}
	if err := l.repo.Create(ctx, input); err != nil {
		return "", err
	}
	return input.UUID, nil
}

// Update 校验设备和区域后修改连接参数。
func (l *Logic) Update(ctx context.Context, input SaveInput) error {
	input = normalizeInput(input)
	if err := validateInput(input, true); err != nil {
		return err
	}
	exists, err := l.repo.Exists(ctx, input.UUID)
	if err != nil {
		return err
	}
	if !exists {
		return ErrNotFound
	}
	hasJob, err := l.repo.HasBehaviorJob(ctx, input.UUID)
	if err != nil {
		return err
	}
	if hasJob {
		return ErrJobInUse
	}
	placeExists, err := l.repo.PlaceExists(ctx, input.PlaceID)
	if err != nil {
		return err
	}
	if !placeExists {
		return ErrPlaceMissing
	}
	return l.repo.Update(ctx, input)
}

// Delete 在确认设备存在且未被业务配置引用后删除设备。
func (l *Logic) Delete(ctx context.Context, uuid string) error {
	uuid = strings.TrimSpace(uuid)
	if uuid == "" {
		return ErrInvalidInput
	}
	exists, err := l.repo.Exists(ctx, uuid)
	if err != nil {
		return err
	}
	if !exists {
		return ErrNotFound
	}
	references, err := l.repo.ReferenceCount(ctx, uuid)
	if err != nil {
		return err
	}
	if references > 0 {
		return ErrInUse
	}
	return l.repo.Delete(ctx, uuid)
}

// normalizeInput 清理前端字符串参数两端的空白字符。
func normalizeInput(input SaveInput) SaveInput {
	input.UUID = strings.TrimSpace(input.UUID)
	input.DeviceID = strings.TrimSpace(input.DeviceID)
	input.ProtocolType = strings.TrimSpace(input.ProtocolType)
	input.IP = strings.TrimSpace(input.IP)
	input.UserName = strings.TrimSpace(input.UserName)
	input.Password = strings.TrimSpace(input.Password)
	input.DeviceName = strings.TrimSpace(input.DeviceName)
	input.DeviceType = strings.TrimSpace(input.DeviceType)
	input.Manufacturer = strings.TrimSpace(input.Manufacturer)
	input.VMSURL = strings.TrimSpace(input.VMSURL)
	input.NVRIP = strings.TrimSpace(input.NVRIP)
	input.NVRPassword = strings.TrimSpace(input.NVRPassword)
	input.PlaceID = strings.TrimSpace(input.PlaceID)
	return input
}

// validateInput 按照现有 Vue 设备表单约束校验请求参数。
func validateInput(input SaveInput, requireUUID bool) error {
	if requireUUID && input.UUID == "" {
		return ErrInvalidInput
	}
	if input.DeviceName == "" || input.UserName == "" || input.Password == "" ||
		input.PlaceID == "" || input.VMSURL == "" || net.ParseIP(input.IP) == nil ||
		input.Port < 1 || input.Port > 65535 || input.ChannelNum < 0 || input.NVRChannel < 0 ||
		input.AnalysisType < 0 || input.AnalysisType > 3 || input.AlarmLevel == nil ||
		*input.AlarmLevel < 1 || *input.AlarmLevel > 4 {
		return ErrInvalidInput
	}
	if !oneOf(input.ProtocolType, "onvif") ||
		!oneOf(input.DeviceType, "ipc", "faceIpc", "NVR") ||
		!oneOf(input.Manufacturer, "hk", "dh", "zn", "rtsp", "other") {
		return ErrInvalidInput
	}
	if host, port, err := net.SplitHostPort(input.VMSURL); err != nil || strings.TrimSpace(host) == "" {
		return ErrInvalidInput
	} else if value, err := strconv.Atoi(port); err != nil || value < 1 || value > 65535 {
		return ErrInvalidInput
	}
	if input.NVRIP != "" && net.ParseIP(input.NVRIP) == nil {
		return ErrInvalidInput
	}
	return nil
}

// oneOf 判断字符串是否属于允许值集合。
func oneOf(value string, allowed ...string) bool {
	for _, item := range allowed {
		if value == item {
			return true
		}
	}
	return false
}

// newUUID 使用系统安全随机数生成标准 UUID v4。
func newUUID() (string, error) {
	var data [16]byte
	if _, err := rand.Read(data[:]); err != nil {
		return "", err
	}
	data[6] = (data[6] & 0x0f) | 0x40
	data[8] = (data[8] & 0x3f) | 0x80
	raw := hex.EncodeToString(data[:])
	return raw[0:8] + "-" + raw[8:12] + "-" + raw[12:16] + "-" + raw[16:20] + "-" + raw[20:32], nil
}
