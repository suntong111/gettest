package behaviorjob

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

var timeRangePattern = regexp.MustCompile(`^(?:[01]\d|2[0-3]):[0-5]\d:[0-5]\d~(?:[01]\d|2[0-3]):[0-5]\d:[0-5]\d$`)

// jobRepository 描述行为规则业务层所需的数据能力。
type jobRepository interface {
	List(context.Context, ListFilter) (ListResult, error)
	Create(context.Context, Job, string) error
	Update(context.Context, Job, string) error
	Delete(context.Context, string) error
	FindDevice(context.Context, string) (DeviceConnection, error)
}

// PhotoCapturer 抽象真实摄像机抓图，供测试和后续厂商 SDK 替换。
type PhotoCapturer interface {
	Capture(context.Context, DeviceConnection) ([]byte, string, error)
}

// PhotoStorage 抽象抓图文件落盘和读取。
type PhotoStorage interface {
	Save([]byte, string) (string, error)
	Open(string) ([]byte, string, error)
}

// Logic 负责行为规则校验、CRUD 编排和抓图保存。
type Logic struct {
	repo     jobRepository
	capturer PhotoCapturer
	storage  PhotoStorage
}

// NewLogic 创建行为规则业务层。
func NewLogic(repo jobRepository, capturer PhotoCapturer, storage PhotoStorage) *Logic {
	return &Logic{repo: repo, capturer: capturer, storage: storage}
}

// List 按规则 UUID 查询配置页面数据。
func (l *Logic) List(ctx context.Context, uuid string) (ListResult, error) {
	return l.repo.List(ctx, ListFilter{UUID: strings.TrimSpace(uuid)})
}

// ListByDevice 按设备 UUID 查询播放器规则框数据。
func (l *Logic) ListByDevice(ctx context.Context, deviceUUID string) (ListResult, error) {
	deviceUUID = strings.TrimSpace(deviceUUID)
	if deviceUUID == "" {
		return ListResult{}, ErrInvalidInput
	}
	return l.repo.List(ctx, ListFilter{DeviceUUID: deviceUUID})
}

// Create 校验前端规则表单并生成 UUID 后新增。
func (l *Logic) Create(ctx context.Context, input Job) (string, error) {
	input = normalizeJob(input)
	execTime, err := validateJob(input, false)
	if err != nil {
		return "", err
	}
	input.UUID, err = newJobUUID()
	if err != nil {
		return "", fmt.Errorf("生成规则 UUID 失败: %w", err)
	}
	if err := l.repo.Create(ctx, input, execTime); err != nil {
		return "", err
	}
	return input.UUID, nil
}

// Update 校验完整规则表单后修改指定 UUID。
func (l *Logic) Update(ctx context.Context, input Job) error {
	input = normalizeJob(input)
	execTime, err := validateJob(input, true)
	if err != nil {
		return err
	}
	return l.repo.Update(ctx, input, execTime)
}

// Delete 校验规则 UUID 后删除真实数据库记录。
func (l *Logic) Delete(ctx context.Context, uuid string) error {
	uuid = strings.TrimSpace(uuid)
	if uuid == "" {
		return ErrInvalidInput
	}
	return l.repo.Delete(ctx, uuid)
}

// CapturePhoto 从设备表读取连接信息、实时抓图并返回前端可访问路径。
func (l *Logic) CapturePhoto(ctx context.Context, deviceUUID string) (string, error) {
	deviceUUID = strings.TrimSpace(deviceUUID)
	if deviceUUID == "" {
		return "", ErrInvalidInput
	}
	device, err := l.repo.FindDevice(ctx, deviceUUID)
	if err != nil {
		return "", err
	}
	if strings.ToLower(strings.TrimSpace(device.ProtocolType)) != "onvif" || device.IP == "" ||
		device.Port < 1 || device.Port > 65535 || device.UserName == "" || device.Password == "" {
		return "", ErrPhotoFailed
	}
	body, contentType, err := l.capturer.Capture(ctx, device)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrPhotoFailed, err)
	}
	name, err := l.storage.Save(body, contentType)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrPhotoFailed, err)
	}
	return "/webMims/photos/cap/" + name, nil
}

// OpenPhoto 有界读取已生成抓图，供静态图片路由返回。
func (l *Logic) OpenPhoto(name string) ([]byte, string, error) { return l.storage.Open(name) }

// normalizeJob 清理字符串并规范执行星期顺序。
func normalizeJob(input Job) Job {
	input.UUID = strings.TrimSpace(input.UUID)
	input.DeviceUUID = strings.TrimSpace(input.DeviceUUID)
	input.JobName = strings.TrimSpace(input.JobName)
	input.JobType = strings.TrimSpace(input.JobType)
	input.AreaCoordinate = strings.TrimSpace(input.AreaCoordinate)
	weeks := strings.Split(input.ExecWeek, ",")
	clean := make([]string, 0, len(weeks))
	seen := make(map[string]bool)
	for _, week := range weeks {
		week = strings.TrimSpace(week)
		if week >= "1" && week <= "7" && !seen[week] {
			seen[week] = true
			clean = append(clean, week)
		}
	}
	sort.Strings(clean)
	input.ExecWeek = strings.Join(clean, ",")
	for index := range input.ExecTime {
		input.ExecTime[index] = strings.TrimSpace(input.ExecTime[index])
	}
	return input
}

// validateJob 校验前端全部字段并编码 execTime 数据库字符串。
func validateJob(input Job, requireUUID bool) (string, error) {
	if (requireUUID && input.UUID == "") || input.DeviceUUID == "" || input.JobName == "" ||
		input.JobType == "" || input.ExecWeek == "" || len(input.ExecTime) == 0 ||
		input.IllegalThreshold < 0 || input.IllegalConfirm < 0 || input.RepeatTime < 0 ||
		input.Sensitivity < 1 || input.Sensitivity > 10 || (input.Enable != 0 && input.Enable != 1) {
		return "", ErrInvalidInput
	}
	var area struct {
		Region []json.RawMessage `json:"region"`
	}
	if err := json.Unmarshal([]byte(input.AreaCoordinate), &area); err != nil || area.Region == nil {
		return "", ErrInvalidInput
	}
	for _, item := range input.ExecTime {
		if !timeRangePattern.MatchString(item) {
			return "", ErrInvalidInput
		}
	}
	body, err := json.Marshal(input.ExecTime)
	if err != nil {
		return "", ErrInvalidInput
	}
	return string(body), nil
}

// decodeExecTime 兼容 JSON 数组、逗号字符串和旧 NULL 数据。
func decodeExecTime(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []string{}
	}
	var values []string
	if json.Unmarshal([]byte(raw), &values) == nil {
		return values
	}
	return strings.Split(raw, ",")
}

// normalizeAreaForResponse 避免旧 NULL 记录令前端 JSON.parse 失败。
func normalizeAreaForResponse(raw string) string {
	var value struct {
		Region []json.RawMessage `json:"region"`
	}
	if json.Unmarshal([]byte(raw), &value) != nil || value.Region == nil {
		return `{"region":[]}`
	}
	return raw
}

// newJobUUID 使用系统安全随机数生成 UUID v4。
func newJobUUID() (string, error) {
	var data [16]byte
	if _, err := rand.Read(data[:]); err != nil {
		return "", err
	}
	data[6] = (data[6] & 0x0f) | 0x40
	data[8] = (data[8] & 0x3f) | 0x80
	raw := hex.EncodeToString(data[:])
	return raw[:8] + "-" + raw[8:12] + "-" + raw[12:16] + "-" + raw[16:20] + "-" + raw[20:], nil
}
