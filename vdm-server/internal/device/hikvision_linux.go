//go:build linux && cgo && hikvision

package device

/*
#cgo CFLAGS: -I${SRCDIR}/../../third_party/hikvision/include
#cgo CXXFLAGS: -I${SRCDIR}/../../third_party/hikvision/include
#cgo LDFLAGS: -lhcnetsdk -lstdc++ -ldl -lpthread
#include "hikvision_bridge.h"
#include <stdlib.h>
*/
import "C"

import (
	"errors"
	"fmt"
	"runtime/cgo"
	"strings"
	"sync"
	"time"
	"unsafe"

	"webmims-vdm/internal/voice"
)

type hikvisionDriver struct {
	mu     sync.Mutex
	closed bool
}

type hikVoiceCallback struct {
	codec  int
	output func([]byte)
}

type hikVoiceSession struct {
	mu       sync.Mutex
	userID   C.int32_t
	voiceID  C.int32_t
	codec    int
	pcm      []byte
	callback cgo.Handle
	closed   bool
}

type hikPlaybackSession struct {
	mu         sync.Mutex
	userID     C.int32_t
	playbackID C.int32_t
	callback   cgo.Handle
	closed     bool
}

// NewHikvisionDriver 加载匹配版本的海康运行库并初始化全局 HCNetSDK。
func NewHikvisionDriver(sdkPath string) (Driver, error) {
	path := C.CString(strings.TrimSpace(sdkPath))
	defer C.free(unsafe.Pointer(path))
	if C.vdm_hik_init(path) == 0 {
		return nil, fmt.Errorf("initialize Hikvision SDK failed, code=%d", uint32(C.vdm_hik_last_error()))
	}
	return &hikvisionDriver{}, nil
}

// StartVoice 登录设备、确认 G711/8kHz 编码并启动语音转发回调。
func (d *hikvisionDriver) StartVoice(item voice.Device, output func([]byte)) (VoiceSession, string, error) {
	d.mu.Lock()
	closed := d.closed
	d.mu.Unlock()
	if closed {
		return nil, "", ErrSDKUnavailable
	}
	userID, err := hikLogin(item)
	if err != nil {
		return nil, "", err
	}
	var codec C.int
	var sampleRate C.int
	if C.vdm_hik_audio_format(userID, &codec, &sampleRate) == 0 {
		code := uint32(C.vdm_hik_last_error())
		C.vdm_hik_logout(userID)
		return nil, "", fmt.Errorf("query audio compression failed, code=%d", code)
	}
	if int(sampleRate) != 0 && int(sampleRate) != 5 {
		C.vdm_hik_logout(userID)
		return nil, "", fmt.Errorf("audio sampling rate code %d is not 8kHz", int(sampleRate))
	}
	if int(codec) != 1 && int(codec) != 2 {
		C.vdm_hik_logout(userID)
		return nil, "", fmt.Errorf("audio codec code %d is unsupported; only G711U/G711A are enabled", int(codec))
	}
	callback := cgo.NewHandle(&hikVoiceCallback{codec: int(codec), output: output})
	channel := item.Channel
	if channel <= 0 {
		channel = 1
	}
	voiceID := C.vdm_hik_start_voice(userID, C.int(channel), C.uintptr_t(callback))
	if voiceID < 0 {
		code := uint32(C.vdm_hik_last_error())
		callback.Delete()
		C.vdm_hik_logout(userID)
		return nil, "", fmt.Errorf("start voice channel %d failed, code=%d", channel, code)
	}
	format := "g711u"
	if int(codec) == 2 {
		format = "g711a"
	}
	return &hikVoiceSession{userID: userID, voiceID: voiceID, codec: int(codec), callback: callback}, format, nil
}

// StartPlayback 登录设备并启动按时间回放的数据回调。
func (d *hikvisionDriver) StartPlayback(item voice.Device, start, end time.Time, output func([]byte)) (PlaybackSession, error) {
	userID, err := hikLogin(item)
	if err != nil {
		return nil, err
	}
	callback := cgo.NewHandle(output)
	channel := item.Channel
	if channel <= 0 {
		channel = 1
	}
	playbackID := C.vdm_hik_start_playback(userID, C.int(channel),
		C.int(start.Year()), C.int(start.Month()), C.int(start.Day()), C.int(start.Hour()), C.int(start.Minute()), C.int(start.Second()),
		C.int(end.Year()), C.int(end.Month()), C.int(end.Day()), C.int(end.Hour()), C.int(end.Minute()), C.int(end.Second()),
		C.uintptr_t(callback))
	if playbackID < 0 {
		code := uint32(C.vdm_hik_last_error())
		callback.Delete()
		C.vdm_hik_logout(userID)
		return nil, fmt.Errorf("start playback channel %d failed, code=%d", channel, code)
	}
	return &hikPlaybackSession{userID: userID, playbackID: playbackID, callback: callback}, nil
}

// Close 清理 HCNetSDK 全局资源；服务关闭前应先停止所有业务会话。
func (d *hikvisionDriver) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return nil
	}
	d.closed = true
	C.vdm_hik_cleanup()
	return nil
}

// WritePCM 将浏览器 PCM 按 20ms 分帧编码为设备要求的 G711 后发送。
func (s *hikVoiceSession) WritePCM(data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return errors.New("Hikvision voice session is closed")
	}
	s.pcm = append(s.pcm, data...)
	for len(s.pcm) >= 320 {
		encoded := encodeG711(s.pcm[:320], s.codec)
		if C.vdm_hik_send_voice(s.voiceID, (*C.uchar)(unsafe.Pointer(&encoded[0])), C.uint32_t(len(encoded))) == 0 {
			return fmt.Errorf("send voice data failed, code=%d", uint32(C.vdm_hik_last_error()))
		}
		s.pcm = s.pcm[320:]
	}
	return nil
}

// Close 停止语音、注销设备并在回调停止后释放 Go 回调句柄。
func (s *hikVoiceSession) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	var result error
	if C.vdm_hik_stop_voice(s.voiceID) == 0 {
		result = fmt.Errorf("stop voice failed, code=%d", uint32(C.vdm_hik_last_error()))
	}
	s.callback.Delete()
	if C.vdm_hik_logout(s.userID) == 0 {
		result = errors.Join(result, fmt.Errorf("logout failed, code=%d", uint32(C.vdm_hik_last_error())))
	}
	return result
}

// Close 停止历史回放、注销设备并释放回调句柄。
func (s *hikPlaybackSession) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	var result error
	if C.vdm_hik_stop_playback(s.playbackID) == 0 {
		result = fmt.Errorf("stop playback failed, code=%d", uint32(C.vdm_hik_last_error()))
	}
	s.callback.Delete()
	if C.vdm_hik_logout(s.userID) == 0 {
		result = errors.Join(result, fmt.Errorf("logout failed, code=%d", uint32(C.vdm_hik_last_error())))
	}
	return result
}

func hikLogin(item voice.Device) (C.int32_t, error) {
	if strings.TrimSpace(item.IP) == "" || item.Port < 1 || item.Port > 65535 || strings.TrimSpace(item.Username) == "" {
		return -1, errors.New("invalid Hikvision login parameters")
	}
	ip := C.CString(item.IP)
	username := C.CString(item.Username)
	password := C.CString(item.Password)
	defer C.free(unsafe.Pointer(ip))
	defer C.free(unsafe.Pointer(username))
	defer C.free(unsafe.Pointer(password))
	userID := C.vdm_hik_login(ip, C.int(item.Port), username, password)
	if userID < 0 {
		return -1, fmt.Errorf("login failed, code=%d", uint32(C.vdm_hik_last_error()))
	}
	return userID, nil
}

//export goHikVoiceCallback
func goHikVoiceCallback(callbackID C.uintptr_t, data *C.char, size C.uint32_t, audioFlag C.uchar) {
	if data == nil || size == 0 || audioFlag != 1 {
		return
	}
	defer func() { _ = recover() }()
	callback := cgo.Handle(callbackID).Value().(*hikVoiceCallback)
	encoded := C.GoBytes(unsafe.Pointer(data), C.int(size))
	callback.output(decodeG711(encoded, callback.codec))
}

//export goHikPlaybackCallback
func goHikPlaybackCallback(callbackID C.uintptr_t, data *C.uchar, size C.uint32_t, _ C.uint32_t) {
	if data == nil || size == 0 {
		return
	}
	defer func() { _ = recover() }()
	output := cgo.Handle(callbackID).Value().(func([]byte))
	output(C.GoBytes(unsafe.Pointer(data), C.int(size)))
}
