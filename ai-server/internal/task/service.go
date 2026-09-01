package task

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"sync"
)

var (
	ErrInvalidParameter    = errors.New("AI编排参数错误")
	ErrTaskNotFound        = errors.New("AI任务不存在")
	ErrTaskDisabled        = errors.New("AI任务未启用")
	ErrUnsupportedAnalysis = errors.New("当前任务不是后端视频分析")
	ErrBindingMismatch     = errors.New("任务与设备绑定不一致")
	ErrMediaUnavailable    = errors.New("AI媒体服务不可用")
	ErrProviderPending     = errors.New("AI部门服务器HTTP协议尚未配置")
)

// TaskRepository 定义ai-server读取现有行为规则需要的最小能力。
type TaskRepository interface {
	Find(ctx context.Context, jobID string) (Detail, error)
	ValidateBinding(ctx context.Context, jobID, deviceUUID string) error
}

// MediaController 定义开发板RTSP在live-server1中的单流生命周期。
type MediaController interface {
	OpenBoard(ctx context.Context, streamName, sourceRTSP string) (MediaResult, error)
	CloseBoard(ctx context.Context, streamName string) error
}

// Service 只负责任务编排；它不读取或转发视频字节。
type Service struct {
	repo  TaskRepository
	media MediaController
	mu    sync.RWMutex
	runs  map[string]Result
}

// NewService 创建独立AI任务编排服务。
func NewService(repo TaskRepository, media MediaController) *Service {
	return &Service{repo: repo, media: media, runs: make(map[string]Result)}
}

// Start 按执行位置启动任务。服务器模式在AI正式HTTP合同到位前明确拒绝，不伪造调用。
func (s *Service) Start(ctx context.Context, input StartRequest) (Result, error) {
	input.JobID = strings.TrimSpace(input.JobID)
	input.DeviceUUID = strings.TrimSpace(input.DeviceUUID)
	input.BoardRTSPURL = strings.TrimSpace(input.BoardRTSPURL)
	if input.JobID == "" || input.DeviceUUID == "" || (input.Mode != ModeServer && input.Mode != ModeBoard) {
		return Result{}, ErrInvalidParameter
	}
	s.mu.RLock()
	existing, running := s.runs[input.JobID]
	s.mu.RUnlock()
	if running {
		if existing.DeviceUUID != input.DeviceUUID || existing.Mode != input.Mode {
			return Result{}, ErrBindingMismatch
		}
		return existing, nil
	}
	item, err := s.repo.Find(ctx, input.JobID)
	if err != nil {
		return Result{}, err
	}
	if item.DeviceUUID != input.DeviceUUID {
		return Result{}, ErrBindingMismatch
	}
	if item.Enable != 1 {
		return Result{}, ErrTaskDisabled
	}
	if item.AnalysisType != 2 {
		return Result{}, ErrUnsupportedAnalysis
	}
	if input.Mode == ModeServer {
		return Result{}, ErrProviderPending
	}
	if !validRTSP(input.BoardRTSPURL) {
		return Result{}, ErrInvalidParameter
	}
	streamName := BuildResultStreamName(input.JobID)
	media, err := s.media.OpenBoard(ctx, streamName, input.BoardRTSPURL)
	if err != nil {
		return Result{}, err
	}
	result := Result{JobID: input.JobID, DeviceUUID: input.DeviceUUID, Mode: ModeBoard, Status: media.Status, StreamName: streamName, RTMP: media.RTMP, HTTPFLV: media.HTTPFLV, HLS: media.HLS}
	s.mu.Lock()
	s.runs[input.JobID] = result
	s.mu.Unlock()
	return result, nil
}

// Get 返回本进程已成功编排的任务状态，不把数据库启用误报成媒体已就绪。
func (s *Service) Get(jobID string) (Result, error) {
	s.mu.RLock()
	result, ok := s.runs[strings.TrimSpace(jobID)]
	s.mu.RUnlock()
	if !ok {
		return Result{}, ErrTaskNotFound
	}
	return result, nil
}

// Stop 只停止指定行为规则对应的开发板流，不重启ZLM或影响其他任务。
func (s *Service) Stop(ctx context.Context, jobID, deviceUUID string) error {
	jobID, deviceUUID = strings.TrimSpace(jobID), strings.TrimSpace(deviceUUID)
	if jobID == "" || deviceUUID == "" {
		return ErrInvalidParameter
	}
	if err := s.repo.ValidateBinding(ctx, jobID, deviceUUID); err != nil {
		return err
	}
	s.mu.RLock()
	result, ok := s.runs[jobID]
	s.mu.RUnlock()
	if !ok {
		return ErrTaskNotFound
	}
	if result.Mode != ModeBoard {
		return ErrProviderPending
	}
	if err := s.media.CloseBoard(ctx, result.StreamName); err != nil {
		return err
	}
	s.mu.Lock()
	delete(s.runs, jobID)
	s.mu.Unlock()
	return nil
}

// BuildResultStreamName 使用现有行为规则UUID形成唯一结果流名。
func BuildResultStreamName(jobID string) string { return "ai-" + sanitize(jobID) }

func validRTSP(raw string) bool {
	parsed, err := url.Parse(raw)
	return err == nil && parsed.Scheme == "rtsp" && parsed.Host != ""
}

func sanitize(value string) string {
	var result strings.Builder
	for _, character := range strings.TrimSpace(value) {
		if character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z' || character >= '0' && character <= '9' || character == '-' || character == '_' {
			result.WriteRune(character)
		} else {
			result.WriteByte('_')
		}
	}
	return result.String()
}
