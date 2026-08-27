package hardwareextension

import (
	"context"
	"errors"
	"testing"
)

// TestDetectorRejectsEmptyUUID 验证空设备标识不会落到数据库查询。
func TestDetectorRejectsEmptyUUID(t *testing.T) {
	logic := NewLogic(nil)
	_, err := logic.Detector(context.Background(), " ")
	if !errors.Is(err, ErrInvalidParameter) {
		t.Fatalf("err=%v", err)
	}
}

// TestSaveBatteryRejectsUnsafeAddress 验证无效硬件地址不会被保存或尝试连接。
func TestSaveBatteryRejectsUnsafeAddress(t *testing.T) {
	logic := NewLogic(nil)
	err := logic.SaveBatteryConfig(context.Background(), BatteryConfig{
		DeviceIP: "192.168.100.120", BatteryIP: "not-an-ip", BatteryPort: 502,
	})
	if !errors.Is(err, ErrInvalidParameter) {
		t.Fatalf("err=%v", err)
	}
}
