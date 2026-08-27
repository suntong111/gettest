package device

import (
	"errors"
	"testing"
	"time"

	"webmims-vdm/internal/voice"
)

type captureDriver struct{ received voice.Device }

func (d *captureDriver) StartVoice(item voice.Device, _ func([]byte)) (VoiceSession, string, error) {
	d.received = item
	return testSession{}, "g711u", nil
}
func (d *captureDriver) StartPlayback(item voice.Device, _, _ time.Time, _ func([]byte)) (PlaybackSession, error) {
	d.received = item
	return testPlaybackSession{}, nil
}
func (d *captureDriver) Close() error { return nil }

type testSession struct{}

func (testSession) WritePCM([]byte) error { return nil }
func (testSession) Close() error          { return nil }

type testPlaybackSession struct{}

func (testPlaybackSession) Close() error { return nil }

// TestManagerMapsExistingHTTPPort 验证不改数据库和前端时仅在 VDM 内映射海康 SDK 端口。
func TestManagerMapsExistingHTTPPort(t *testing.T) {
	driver := &captureDriver{}
	manager := NewManager(driver, 8000)
	session, _, err := manager.StartVoice([]voice.Device{{IP: "192.0.2.10", Port: 80, Manufactor: "hk"}}, func([]byte) {})
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	if driver.received.Port != 8000 {
		t.Fatalf("SDK port=%d want=8000", driver.received.Port)
	}
}

// TestManagerRejectsDahuaWithoutHeaders 验证大华资料不足时不会返回伪成功。
func TestManagerRejectsDahuaWithoutHeaders(t *testing.T) {
	manager := NewManager(&captureDriver{}, 8000)
	_, _, err := manager.StartVoice([]voice.Device{{Manufactor: "dh"}}, func([]byte) {})
	if !errors.Is(err, ErrManufacturerUnsupported) {
		t.Fatalf("error=%v", err)
	}
}
