package auxiliary

import "testing"

// TestAllowedCommands 验证只接受原程序和现有Vue使用的四个辅助命令。
func TestAllowedCommands(t *testing.T) {
	allowed := []string{"tt:Wiper|on", "tt:Wiper|off", "tt:IRLamper|on", "tt:IRLamper|off"}
	for _, command := range allowed {
		if !isAllowedCommand(command) {
			t.Fatalf("expected command %q to be allowed", command)
		}
	}
	for _, command := range []string{"", "tt:Wiper", "tt:Wiper|ON", "tt:Reboot|on"} {
		if isAllowedCommand(command) {
			t.Fatalf("expected command %q to be rejected", command)
		}
	}
}

// TestNormalizeManufacturer 验证设备表中的厂家历史值会归一化且不会改变命令协议。
func TestNormalizeManufacturer(t *testing.T) {
	tests := map[string]string{
		"hk": "hk", "Hikvision": "hk", "海康": "hk",
		"dh": "dh", "Dahua": "dh", "大华": "dh",
		"zn": "zn", "rtsp": "rtsp", "unknown": "other",
	}
	for input, want := range tests {
		if got := normalizeManufacturer(input); got != want {
			t.Fatalf("manufacturer=%q got=%q want=%q", input, got, want)
		}
	}
}
