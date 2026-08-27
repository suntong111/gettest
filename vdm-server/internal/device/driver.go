// Package device defines the hardware SDK boundary used by VDM voice and playback logic.
package device

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"webmims-vdm/internal/voice"
)

var (
	// ErrSDKUnavailable 表示当前构建未启用 Linux 海康 CGO 驱动或运行库未加载。
	ErrSDKUnavailable = errors.New("hardware SDK unavailable")
	// ErrManufacturerUnsupported 表示厂家尚无可安全调用的官方 SDK 适配。
	ErrManufacturerUnsupported = errors.New("device manufacturer unsupported")
)

// VoiceSession 是一个已登录设备并已启动的语音转发会话。
type VoiceSession interface {
	WritePCM([]byte) error
	Close() error
}

// PlaybackSession 是一个已启动的历史录像数据回调会话。
type PlaybackSession interface {
	Close() error
}

// Driver 封装厂商 SDK 的语音和历史录像能力。
type Driver interface {
	StartVoice(voice.Device, func([]byte)) (VoiceSession, string, error)
	StartPlayback(voice.Device, time.Time, time.Time, func([]byte)) (PlaybackSession, error)
	Close() error
}

// Manager 根据前端沿用的 manufactor 字段选择厂商驱动。
type Manager struct {
	hikvision  Driver
	hikSDKPort int
}

// NewManager 创建硬件驱动路由；海康 SDK 端口来自 VDM 独立配置，不复用 ONVIF 或 RTSP 端口。
func NewManager(hikvision Driver, hikSDKPort int) *Manager {
	return &Manager{hikvision: hikvision, hikSDKPort: hikSDKPort}
}

// StartVoice 为每台设备建立真实 SDK 会话，任意一台失败都会回滚已打开句柄。
func (m *Manager) StartVoice(devices []voice.Device, receive func([]byte)) (voice.HardwareVoiceSession, string, error) {
	if len(devices) == 0 {
		return nil, "", errors.New("device list is empty")
	}
	group := &voiceGroup{}
	format := ""
	for _, item := range devices {
		driver, normalized, err := m.resolve(item)
		if err != nil {
			_ = group.Close()
			return nil, "", err
		}
		session, currentFormat, err := driver.StartVoice(normalized, receive)
		if err != nil {
			_ = group.Close()
			return nil, "", fmt.Errorf("device %s:%d: %w", normalized.IP, normalized.Port, err)
		}
		if format == "" {
			format = currentFormat
		}
		group.sessions = append(group.sessions, session)
	}
	return group, format, nil
}

// StartPlayback 为一台设备启动真实历史码流回调。
func (m *Manager) StartPlayback(item voice.Device, start, end time.Time, receive func([]byte)) (PlaybackSession, error) {
	driver, normalized, err := m.resolve(item)
	if err != nil {
		return nil, err
	}
	return driver.StartPlayback(normalized, start, end, receive)
}

// Close 释放厂商 SDK 全局资源。
func (m *Manager) Close() error {
	if m.hikvision == nil {
		return nil
	}
	return m.hikvision.Close()
}

// resolve 归一化厂家，并在不修改数据库的情况下为海康调用使用 VDM 配置的 SDK 端口。
func (m *Manager) resolve(item voice.Device) (Driver, voice.Device, error) {
	switch strings.ToLower(strings.TrimSpace(item.Manufactor)) {
	case "hk", "hik", "hikvision", "海康", "海康威视":
		if m.hikvision == nil {
			return nil, item, ErrSDKUnavailable
		}
		item.Port = m.hikSDKPort
		return m.hikvision, item, nil
	case "dh", "dahua", "大华":
		return nil, item, fmt.Errorf("%w: dahua SDK headers and voice demo are missing", ErrManufacturerUnsupported)
	default:
		return nil, item, fmt.Errorf("%w: %q", ErrManufacturerUnsupported, item.Manufactor)
	}
}

type voiceGroup struct {
	mu       sync.Mutex
	sessions []VoiceSession
	closed   bool
}

// WritePCM 把同一份浏览器 PCM 发送到本次广播选择的全部设备。
func (g *voiceGroup) WritePCM(data []byte) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.closed {
		return errors.New("voice session is closed")
	}
	for _, session := range g.sessions {
		if err := session.WritePCM(data); err != nil {
			return err
		}
	}
	return nil
}

// Close 逆序关闭所有语音句柄和登录句柄。
func (g *voiceGroup) Close() error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.closed {
		return nil
	}
	g.closed = true
	var result error
	for index := len(g.sessions) - 1; index >= 0; index-- {
		result = errors.Join(result, g.sessions[index].Close())
	}
	return result
}
