package live

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"sync"

	"go.uber.org/zap"
	"webmims-vms/internal/config"
)

// Session 保存一个运行中的普通点播或AI分析codec任务。
type Session struct {
	Key       string
	Request   LiveRequest
	AIModel   string
	SourceURL string
	Response  LiveResponse
	Process   Process
}

// SessionInfo 是状态接口可安全返回的会话摘要，不包含源地址或凭据。
type SessionInfo struct {
	DeviceID  string `json:"deviceId"`
	UUID      string `json:"uuid"`
	ChannelID int    `json:"channelId"`
	SubType   string `json:"subType"`
	PushModel string `json:"pushModel"`
	StreamID  string `json:"streamId"`
	Analysis  bool   `json:"analysis"`
}

// Service 编排源地址解析、播放地址生成和codec进程生命周期。
type Service struct {
	cfg      config.Config
	resolver SourceResolver
	launcher Launcher
	verifier PublisherVerifier
	log      *zap.Logger
	mu       sync.RWMutex
	sessions map[string]*Session
}

// NewService 创建独立VMS业务服务。
func NewService(cfg config.Config, resolver SourceResolver, launcher Launcher, log *zap.Logger, verifiers ...PublisherVerifier) *Service {
	var verifier PublisherVerifier
	if len(verifiers) > 0 {
		verifier = verifiers[0]
	}
	return &Service{cfg: cfg, resolver: resolver, launcher: launcher, verifier: verifier, log: log, sessions: make(map[string]*Session)}
}

// OpenLive 启动或幂等复用普通点播任务。
func (s *Service) OpenLive(ctx context.Context, request LiveRequest) (LiveResponse, error) {
	if err := request.Normalize(); err != nil {
		return LiveResponse{}, err
	}
	return s.open(ctx, request, "")
}

// OpenVideo 按当前原VMS的设备直连协议启动普通点播任务。
func (s *Service) OpenVideo(ctx context.Context, request LiveRequest) (LiveResponse, error) {
	if err := request.NormalizeVideo(); err != nil {
		return LiveResponse{}, err
	}
	return s.open(ctx, request, "")
}

// OpenAnalysis 按原codec -aimodel证据启动AI分析任务。
func (s *Service) OpenAnalysis(ctx context.Context, request AnalysisRequest) (LiveResponse, error) {
	if strings.TrimSpace(request.Analysis) == "" {
		return LiveResponse{}, ErrInvalidParameter
	}
	if err := request.LiveRequest.Normalize(); err != nil {
		return LiveResponse{}, err
	}
	resolver, ok := s.resolver.(AnalysisResolver)
	if !ok {
		return LiveResponse{}, ErrAnalysisNotFound
	}
	modelPath, err := resolver.ResolveAnalysis(ctx, request.Analysis)
	if err != nil {
		return LiveResponse{}, err
	}
	return s.open(ctx, request.LiveRequest, modelPath)
}

// open 校验请求、解析真实输入并启动一个受管理的codec进程。
func (s *Service) open(ctx context.Context, request LiveRequest, aiModel string) (LiveResponse, error) {
	key := request.SessionKey(aiModel)
	s.mu.RLock()
	existing := s.sessions[key]
	s.mu.RUnlock()
	if existing != nil {
		return existing.Response, nil
	}
	sourceURL, err := s.resolver.Resolve(ctx, request)
	if err != nil {
		return LiveResponse{}, err
	}
	response, outputURL, err := s.buildAddresses(request)
	if err != nil {
		return LiveResponse{}, err
	}
	process, err := s.launcher.Start(StartSpec{SessionKey: key, Identity: request.Identity(), StreamName: request.StreamName(), SourceURL: sourceURL, OutputURL: outputURL, AIModel: aiModel})
	if err != nil {
		return LiveResponse{}, err
	}
	if s.verifier != nil {
		if err := s.verifier.WaitPublished(ctx, request.StreamName()); err != nil {
			_ = process.Stop()
			return LiveResponse{}, err
		}
	}
	session := &Session{Key: key, Request: request, AIModel: aiModel, SourceURL: sourceURL, Response: response, Process: process}
	s.mu.Lock()
	if conflict := s.sessions[key]; conflict != nil {
		s.mu.Unlock()
		_ = process.Stop()
		return conflict.Response, nil
	}
	s.sessions[key] = session
	s.mu.Unlock()
	go s.removeWhenExited(session)
	return response, nil
}

// CloseLive 停止一个普通点播任务。
func (s *Service) CloseLive(request LiveRequest) error { return s.close(request, "") }

// CloseVideo 按当前原VMS设备直连字段停止普通点播任务。
func (s *Service) CloseVideo(request LiveRequest) error {
	if err := request.NormalizeVideo(); err != nil {
		return err
	}
	return s.closeNormalized(request, "")
}

// CloseAnalysis 停止指定模型的AI分析任务。
func (s *Service) CloseAnalysis(request AnalysisRequest) error {
	if strings.TrimSpace(request.Analysis) == "" {
		return ErrInvalidParameter
	}
	resolver, ok := s.resolver.(AnalysisResolver)
	if !ok {
		return ErrAnalysisNotFound
	}
	modelPath, err := resolver.ResolveAnalysis(context.Background(), request.Analysis)
	if err != nil {
		return err
	}
	return s.close(request.LiveRequest, modelPath)
}

// close 从会话表移除任务并幂等停止外部codec。
func (s *Service) close(request LiveRequest, aiModel string) error {
	if err := request.Normalize(); err != nil {
		return err
	}
	return s.closeNormalized(request, aiModel)
}

// closeNormalized 停止已经按对应协议校验过的会话。
func (s *Service) closeNormalized(request LiveRequest, aiModel string) error {
	key := request.SessionKey(aiModel)
	s.mu.Lock()
	session := s.sessions[key]
	if session != nil {
		delete(s.sessions, key)
	}
	s.mu.Unlock()
	if session == nil {
		return ErrSessionNotFound
	}
	if err := session.Process.Stop(); err != nil {
		return fmt.Errorf("stop codec: %w", err)
	}
	return nil
}

// ListSessions 返回不含源URL和设备凭据的运行任务摘要。
func (s *Service) ListSessions() []SessionInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]SessionInfo, 0, len(s.sessions))
	for _, session := range s.sessions {
		result = append(result, SessionInfo{DeviceID: string(session.Request.DeviceID), UUID: session.Request.UUID, ChannelID: session.Request.ChannelID, SubType: session.Request.SubType, PushModel: session.Request.PushModel, StreamID: session.Request.StreamName(), Analysis: session.AIModel != ""})
	}
	return result
}

// StopAll 在服务退出时停止全部codec子进程。
func (s *Service) StopAll() {
	s.mu.Lock()
	sessions := s.sessions
	s.sessions = make(map[string]*Session)
	s.mu.Unlock()
	for _, session := range sessions {
		if err := session.Process.Stop(); err != nil {
			s.log.Error("stop codec during shutdown failed", zap.String("session_key", session.Key), zap.Error(err))
		}
	}
}

// removeWhenExited 清理自行退出的codec任务，避免状态表保留假在线会话。
func (s *Service) removeWhenExited(session *Session) {
	err, ok := <-session.Process.Done()
	s.mu.Lock()
	if s.sessions[session.Key] == session {
		delete(s.sessions, session.Key)
	}
	s.mu.Unlock()
	if ok && err != nil {
		s.log.Error("codec process exited", zap.String("session_key", session.Key), zap.String("stream_name", session.Request.StreamName()), zap.Error(err))
	}
}

// buildAddresses 按原push/pull及live/{stream}规则生成推流和播放地址。
func (s *Service) buildAddresses(request LiveRequest) (LiveResponse, string, error) {
	pushBase, pullBase := s.cfg.PaaS.Push, s.cfg.PaaS.Pull
	if request.PushModel == "lan" {
		pushBase, pullBase = s.cfg.PaaS.PushLAN, s.cfg.PaaS.PullLAN
	}
	pushBase = ensureScheme(pushBase, "rtmp")
	pullBase = ensureScheme(pullBase, "https")
	if _, err := url.ParseRequestURI(pushBase); err != nil {
		return LiveResponse{}, "", ErrInvalidParameter
	}
	if _, err := url.ParseRequestURI(pullBase); err != nil {
		return LiveResponse{}, "", ErrInvalidParameter
	}
	streamPath := "/live/" + request.StreamName()
	return LiveResponse{
		URL:     strings.TrimRight(pushBase, "/") + streamPath,
		HTTPFLV: strings.TrimRight(pullBase, "/") + streamPath + ".flv",
		HLS:     strings.TrimRight(pullBase, "/") + streamPath + ".m3u8",
	}, strings.TrimRight(pushBase, "/") + streamPath, nil
}

// ensureScheme 兼容原server.conf中没有协议头的push地址。
func ensureScheme(address, defaultScheme string) string {
	address = strings.TrimSpace(address)
	if !strings.Contains(address, "://") {
		return defaultScheme + "://" + address
	}
	return address
}
