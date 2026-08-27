// Package playback turns Hikvision historical PS callbacks into browser-compatible HTTP-FLV.
package playback

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"time"

	"webmims-vdm/internal/device"
	"webmims-vdm/internal/media"
	"webmims-vdm/internal/voice"
)

// Hardware 是历史回放所需的厂商驱动能力。
type Hardware interface {
	StartPlayback(voice.Device, time.Time, time.Time, func([]byte)) (device.PlaybackSession, error)
}

// Service 管理 SDK 历史码流、ffmpeg 转封装和 HTTP-FLV 注册表。
type Service struct {
	hardware   Hardware
	registry   *media.Registry
	ffmpegPath string
	pullBase   string
}

// NewService 创建历史录像业务层。
func NewService(hardware Hardware, registry *media.Registry, ffmpegPath, pullBase string) *Service {
	return &Service{hardware: hardware, registry: registry, ffmpegPath: ffmpegPath, pullBase: strings.TrimRight(pullBase, "/")}
}

// Start 校验时间后真实启动 SDK 回放和 FLV 转封装，成功才返回播放 URL。
func (s *Service) Start(request voice.PlaybackRequest, id string) (string, error) {
	start, err := parseTime(request.StartTime)
	if err != nil {
		return "", fmt.Errorf("invalid startTime: %w", err)
	}
	end, err := parseTime(request.EndTime)
	if err != nil {
		return "", fmt.Errorf("invalid endTime: %w", err)
	}
	if !end.After(start) {
		return "", errors.New("endTime must be after startTime")
	}
	stream := s.registry.Create(id)
	command := exec.Command(s.ffmpegPath,
		"-hide_banner", "-loglevel", "error", "-fflags", "+genpts+nobuffer",
		"-f", "mpeg", "-i", "pipe:0",
		"-map", "0:v:0?", "-map", "0:a:0?",
		"-c:v", "copy", "-c:a", "aac", "-ar", "8000", "-ac", "1",
		"-f", "flv", "pipe:1")
	stdin, err := command.StdinPipe()
	if err != nil {
		s.registry.Delete(id)
		return "", err
	}
	stdout, err := command.StdoutPipe()
	if err != nil {
		s.registry.Delete(id)
		return "", err
	}
	var stderr bytes.Buffer
	command.Stderr = &stderr
	if err := command.Start(); err != nil {
		s.registry.Delete(id)
		return "", fmt.Errorf("start ffmpeg: %w", err)
	}
	var inputMu sync.Mutex
	session, err := s.hardware.StartPlayback(request.Device, start, end, func(data []byte) {
		inputMu.Lock()
		_, _ = stdin.Write(data)
		inputMu.Unlock()
	})
	if err != nil {
		_ = stdin.Close()
		_ = command.Process.Kill()
		_ = command.Wait()
		s.registry.Delete(id)
		return "", err
	}
	go func() {
		_, copyErr := io.Copy(stream, stdout)
		stream.CloseWithError(copyErr)
	}()
	go func() {
		<-stream.Done()
		_ = stdin.Close()
		_ = command.Process.Kill()
		_ = session.Close()
		_ = command.Wait()
	}()
	return s.pullBase + "/live/" + id + ".flv", nil
}

func parseTime(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	for _, layout := range []string{"2006-01-02 15:04:05", time.RFC3339, "2006-01-02T15:04:05"} {
		if parsed, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, fmt.Errorf("unsupported value %q", value)
}
