package voice

import (
	"errors"
	"sync"
	"testing"
	"time"
)

type sessionTestHardware struct {
	mu       sync.Mutex
	starts   int
	sessions []*sessionTestVoice
}

// StartVoice 记录测试期间实际创建的硬件会话数量。
func (h *sessionTestHardware) StartVoice(_ []Device, _ func([]byte)) (HardwareVoiceSession, string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	session := &sessionTestVoice{}
	h.starts++
	h.sessions = append(h.sessions, session)
	return session, "g711a", nil
}

type sessionTestVoice struct {
	mu     sync.Mutex
	closed bool
	writes int
}

// WritePCM 模拟硬件接收浏览器 PCM。
func (s *sessionTestVoice) WritePCM([]byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return errors.New("closed")
	}
	s.writes++
	return nil
}

// Close 记录硬件会话已释放。
func (s *sessionTestVoice) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	return nil
}

func TestRepeatedLiveRequestIsIdempotent(t *testing.T) {
	hardware := &sessionTestHardware{}
	service := NewService(hardware, nil, func([]byte) {})
	request := PlayRequest{Device: []Device{{IP: "192.0.2.10", Port: 80, Username: "admin", Password: "secret", Manufactor: "hk", Channel: 1}}}

	firstFormat, err := service.StartTalk(request)
	if err != nil {
		t.Fatal(err)
	}
	secondFormat, err := service.StartTalk(request)
	if err != nil {
		t.Fatal(err)
	}
	if firstFormat != "g711a" || secondFormat != firstFormat || hardware.starts != 1 {
		t.Fatalf("duplicate request was not idempotent: first=%q second=%q starts=%d", firstFormat, secondFormat, hardware.starts)
	}

	conflict := request
	conflict.Device = []Device{{IP: "192.0.2.11", Manufactor: "hk"}}
	if _, err := service.StartTalk(conflict); err == nil || err.Error() != "another voice session is active" {
		t.Fatalf("unexpected active-session result: %v", err)
	}
}

func TestStaleWebSocketCannotCloseNewSession(t *testing.T) {
	hardware := &sessionTestHardware{}
	service := NewService(hardware, nil, func([]byte) {})
	first := PlayRequest{Device: []Device{{IP: "192.0.2.20", Manufactor: "hk"}}}
	if _, err := service.StartTalk(first); err != nil {
		t.Fatal(err)
	}
	firstGeneration, err := service.AttachWebSocket()
	if err != nil {
		t.Fatal(err)
	}
	service.DetachWebSocket(firstGeneration)

	second := PlayRequest{Device: []Device{{IP: "192.0.2.21", Manufactor: "hk"}}}
	if _, err := service.StartTalk(second); err != nil {
		t.Fatal(err)
	}
	secondGeneration, err := service.AttachWebSocket()
	if err != nil {
		t.Fatal(err)
	}
	service.DetachWebSocket(firstGeneration)
	if err := service.WritePCM(secondGeneration, []byte{0, 0}); err != nil {
		t.Fatalf("stale disconnect closed the current session: %v", err)
	}
}

func TestExpiredPendingSessionOnlyClosesItsOwnGeneration(t *testing.T) {
	hardware := &sessionTestHardware{}
	service := NewService(hardware, nil, func([]byte) {})
	service.attachLimit = 10 * time.Millisecond
	request := PlayRequest{Device: []Device{{IP: "192.0.2.30", Manufactor: "hk"}}}
	if _, err := service.StartTalk(request); err != nil {
		t.Fatal(err)
	}
	time.Sleep(30 * time.Millisecond)
	if _, err := service.AttachWebSocket(); err == nil || err.Error() != "no pending voice session" {
		t.Fatalf("pending session did not expire: %v", err)
	}
}
