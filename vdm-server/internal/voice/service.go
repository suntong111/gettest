package voice

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"
)

// Hardware 是语音逻辑依赖的最小厂商 SDK 边界。
type Hardware interface {
	StartVoice([]Device, func([]byte)) (HardwareVoiceSession, string, error)
}

// HardwareVoiceSession 是可接收浏览器 PCM 的硬件会话。
type HardwareVoiceSession interface {
	WritePCM([]byte) error
	Close() error
}

// Service 管理前端固定协议下唯一的活动对讲或广播会话。
type Service struct {
	mu           sync.Mutex
	startMu      sync.Mutex
	hardware     Hardware
	store        *Store
	output       func([]byte)
	active       HardwareVoiceSession
	activeKey    string
	activeFormat string
	attached     bool
	generation   uint64
	attachLimit  time.Duration
}

// NewService 创建语音业务层；output 用于把设备回调 PCM 发往当前浏览器。
func NewService(hardware Hardware, store *Store, output func([]byte)) *Service {
	return &Service{hardware: hardware, store: store, output: output, attachLimit: 30 * time.Second}
}

// StartTalk 启动单设备双向对讲并等待前端随后建立 WebSocket。
func (s *Service) StartTalk(request PlayRequest) (string, error) {
	if len(request.Device) != 1 {
		return "", fmt.Errorf("talk device length  %d is err", len(request.Device))
	}
	return s.startLive("talk", request.Device)
}

// StartBroadcast 启动多设备实时广播并等待前端随后建立 WebSocket。
func (s *Service) StartBroadcast(request PlayRequest) (string, error) {
	if len(request.Device) == 0 {
		return "", errors.New("broadcast device length 0 is err")
	}
	return s.startLive("broadcast", request.Device)
}

// StartFilecast 从文件库读取真实 PCM，并按 8kHz/16-bit 的节奏发送到设备。
func (s *Service) StartFilecast(request PlayRequest) (string, error) {
	if len(request.Device) == 0 {
		return "", errors.New("filecast device length 0 is err")
	}
	file, err := s.store.Open(request.FileName)
	if err != nil {
		return "", err
	}
	if request.Loop <= 0 {
		request.Loop = 1
	}
	session, format, err := s.hardware.StartVoice(request.Device, func([]byte) {})
	if err != nil {
		_ = file.Close()
		return "", err
	}
	go s.sendFile(session, file, request.Loop)
	return format, nil
}

// AttachWebSocket 把 POST 已创建的会话绑定给紧随其后的唯一 WebSocket，并返回会话代次。
func (s *Service) AttachWebSocket() (uint64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active == nil {
		return 0, errors.New("no pending voice session")
	}
	if s.attached {
		return 0, errors.New("voice session already has a websocket")
	}
	s.attached = true
	return s.generation, nil
}

// WritePCM 把浏览器发送的原始 PCM 交给当前硬件会话编码和发送。
func (s *Service) WritePCM(generation uint64, data []byte) error {
	s.mu.Lock()
	session := s.active
	attached := s.attached
	currentGeneration := s.generation
	s.mu.Unlock()
	if session == nil || !attached || currentGeneration != generation {
		return errors.New("voice websocket is not attached")
	}
	return session.WritePCM(data)
}

// DetachWebSocket 只释放当前 WebSocket 自己绑定的会话，避免旧连接误关新会话。
func (s *Service) DetachWebSocket(generation uint64) { _ = s.stopGeneration(generation) }

// Close 停止服务退出时仍存活的会话。
func (s *Service) Close() error { return s.stopLive() }

func (s *Service) startLive(method string, devices []Device) (string, error) {
	s.startMu.Lock()
	defer s.startMu.Unlock()
	key, err := liveSessionKey(method, devices)
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	if s.active != nil {
		if s.activeKey == key {
			format := s.activeFormat
			s.mu.Unlock()
			return format, nil
		}
		s.mu.Unlock()
		return "", errors.New("another voice session is active")
	}
	s.mu.Unlock()
	session, format, err := s.hardware.StartVoice(devices, s.output)
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	s.active = session
	s.activeKey = key
	s.activeFormat = format
	s.attached = false
	s.generation++
	generation := s.generation
	s.mu.Unlock()
	time.AfterFunc(s.attachLimit, func() {
		s.mu.Lock()
		expired := s.generation == generation && s.active != nil && !s.attached
		s.mu.Unlock()
		if expired {
			_ = s.stopGeneration(generation)
		}
	})
	return format, nil
}

func (s *Service) stopLive() error {
	s.mu.Lock()
	session := s.active
	s.active = nil
	s.activeKey = ""
	s.activeFormat = ""
	s.attached = false
	s.generation++
	s.mu.Unlock()
	if session == nil {
		return nil
	}
	return session.Close()
}

// stopGeneration 仅关闭指定代次，过期 WebSocket 的断开事件不会影响后续会话。
func (s *Service) stopGeneration(generation uint64) error {
	s.mu.Lock()
	if s.active == nil || s.generation != generation {
		s.mu.Unlock()
		return nil
	}
	session := s.active
	s.active = nil
	s.activeKey = ""
	s.activeFormat = ""
	s.attached = false
	s.generation++
	s.mu.Unlock()
	return session.Close()
}

// liveSessionKey 生成仅用于进程内幂等判断的会话键，不写入日志或磁盘。
func liveSessionKey(method string, devices []Device) (string, error) {
	payload, err := json.Marshal(struct {
		Method  string   `json:"method"`
		Devices []Device `json:"devices"`
	}{Method: method, Devices: devices})
	if err != nil {
		return "", fmt.Errorf("build voice session key: %w", err)
	}
	return string(payload), nil
}

func (s *Service) sendFile(session HardwareVoiceSession, file io.ReadCloser, loops int) {
	defer file.Close()
	defer session.Close()
	payload, err := io.ReadAll(file)
	if err != nil {
		return
	}
	const pcmFrameBytes = 320
	frame := make([]byte, pcmFrameBytes)
	for loop := 0; loop < loops; loop++ {
		for offset := 0; offset < len(payload); offset += pcmFrameBytes {
			for index := range frame {
				frame[index] = 0
			}
			end := offset + pcmFrameBytes
			if end > len(payload) {
				end = len(payload)
			}
			copy(frame, payload[offset:end])
			if session.WritePCM(frame) != nil {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
}
