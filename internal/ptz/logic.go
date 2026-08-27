package ptz

import (
	"context"
	"fmt"
	"strings"
	"time"
)

const stepDuration = 100 * time.Millisecond

// Logic 负责 PTZ 参数校验、速度换算、方向映射和硬件调用编排。
type Logic struct {
	repo       *Repository
	controller Controller
}

// NewLogic 创建云台控制业务层。
func NewLogic(repo *Repository, controller Controller) *Logic {
	return &Logic{repo: repo, controller: controller}
}

// Move 按原程序语义执行持续移动、停止或100毫秒点动。
func (l *Logic) Move(ctx context.Context, request MoveRequest) (MoveResult, error) {
	request.UUID = strings.TrimSpace(request.UUID)
	request.Cmd = strings.TrimSpace(request.Cmd)
	velocity, onvifSpeed, err := buildVelocity(request.Cmd, request.Speed)
	if err != nil || request.UUID == "" {
		return MoveResult{}, ErrInvalidParameter
	}
	device, err := l.repo.FindConnection(ctx, request.UUID)
	if err != nil {
		return MoveResult{}, err
	}
	device.ProtocolType = strings.ToLower(strings.TrimSpace(device.ProtocolType))
	device.Manufacturer = normalizeManufacturer(device.Manufacturer)
	device.IP = strings.TrimSpace(device.IP)
	device.UserName = strings.TrimSpace(device.UserName)
	if device.ProtocolType != "onvif" {
		return MoveResult{Device: device, Speed: onvifSpeed}, ErrUnsupportedDevice
	}
	if device.IP == "" || device.Port < 1 || device.Port > 65535 || device.UserName == "" || device.Password == "" {
		return MoveResult{Device: device, Speed: onvifSpeed}, ErrConnectionMissing
	}
	result := MoveResult{Device: device, Speed: onvifSpeed}
	if request.Step {
		if err := l.controller.ContinuousMove(ctx, device, velocity); err != nil {
			return result, err
		}
		timer := time.NewTimer(stepDuration)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return result, fmt.Errorf("%w: point move interrupted: %w", ErrONVIFRequest, ctx.Err())
		case <-timer.C:
		}
		return result, l.controller.Stop(ctx, device, request.Cmd)
	}
	if request.Stop {
		return result, l.controller.Stop(ctx, device, request.Cmd)
	}
	return result, l.controller.ContinuousMove(ctx, device, velocity)
}

// normalizeManufacturer 兼容前端固定值及历史全称，未知厂家统一按other走标准ONVIF。
func normalizeManufacturer(manufacturer string) string {
	switch strings.ToLower(strings.TrimSpace(manufacturer)) {
	case "hk", "hik", "hikvision", "海康":
		return "hk"
	case "dh", "dahua", "大华":
		return "dh"
	case "zn", "佐安":
		return "zn"
	case "rtsp":
		return "rtsp"
	default:
		return "other"
	}
}

// buildVelocity 把前端1到7档速度转换为原程序使用的0.2到0.8 ONVIF速度向量。
func buildVelocity(cmd string, speed int) (Velocity, float64, error) {
	if speed < 1 || speed > 7 {
		return Velocity{}, 0, ErrInvalidParameter
	}
	value := float64(speed+1) * 0.1
	switch cmd {
	case "up":
		return Velocity{Tilt: value}, value, nil
	case "down":
		return Velocity{Tilt: -value}, value, nil
	case "left":
		return Velocity{Pan: -value}, value, nil
	case "right":
		return Velocity{Pan: value}, value, nil
	case "zoomIn":
		return Velocity{Zoom: value}, value, nil
	case "zoomOut":
		return Velocity{Zoom: -value}, value, nil
	default:
		return Velocity{}, 0, ErrInvalidParameter
	}
}
