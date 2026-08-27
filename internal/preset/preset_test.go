package preset

import (
	"context"
	"testing"
)

// fakePresetController 记录业务层选择的真实Token，避免单元测试伪装硬件成功。
type fakePresetController struct {
	presets   []RawPreset
	gotoToken string
}

// GetPresets 返回测试声明的摄像机预置位样本。
func (f *fakePresetController) GetPresets(context.Context, DeviceConnection) ([]RawPreset, error) {
	return f.presets, nil
}

// GotoPreset 记录业务层最终提交给ONVIF Client的真实Token。
func (f *fakePresetController) GotoPreset(_ context.Context, _ DeviceConnection, token string) error {
	f.gotoToken = token
	return nil
}

// TestMapPresetItems 验证数字和非数字Token均能生成前端需要的唯一数字index。
func TestMapPresetItems(t *testing.T) {
	raw := []RawPreset{
		{Token: "3", Name: "数字Token", Pan: 0.1, Tilt: 0.2},
		{Token: "Preset001", Name: "海康Token", Pan: -0.3, Tilt: 0.4},
		{Token: "3", Name: "重复Token", Pan: 0.5, Tilt: -0.6},
	}
	items := mapPresetItems(raw, 1)
	if len(items) != 3 {
		t.Fatalf("expected 3 items, got %d", len(items))
	}
	if items[0].Index != 3 || items[1].Index != 1 || items[2].Index != 2 {
		t.Fatalf("unexpected indexes: %#v", items)
	}
	for _, item := range items {
		if item.Zoom != 1 {
			t.Fatalf("frontend compatibility zoom must equal channel: %#v", item)
		}
	}
}

// TestNormalizeManufacturer 验证海康、大华和未知厂家映射。
func TestNormalizeManufacturer(t *testing.T) {
	tests := map[string]string{"Hikvision": "hk", "海康": "hk", "Dahua": "dh", "大华": "dh", "vendor-x": "other"}
	for input, expected := range tests {
		if actual := normalizeManufacturer(input); actual != expected {
			t.Fatalf("normalizeManufacturer(%q)=%q, want %q", input, actual, expected)
		}
	}
}

// TestFindPresetToken 验证数字和字符串Token都能按GET列表编号准确反向映射。
func TestFindPresetToken(t *testing.T) {
	raw := []RawPreset{{Token: "3", Name: "数字"}, {Token: "Preset001", Name: "字符串"}}
	if token, found := findPresetToken(raw, 1, 3); !found || token != "3" {
		t.Fatalf("numeric token=%q found=%v", token, found)
	}
	if token, found := findPresetToken(raw, 1, 1); !found || token != "Preset001" {
		t.Fatalf("string token=%q found=%v", token, found)
	}
	if _, found := findPresetToken(raw, 1, 9); found {
		t.Fatal("missing index should not resolve")
	}
}

// TestPresetIndexUnmarshal 验证现有前端数字及历史数字字符串请求都能绑定。
func TestPresetIndexUnmarshal(t *testing.T) {
	for _, sample := range []string{`1`, `"1"`} {
		var index PresetIndex
		if err := index.UnmarshalJSON([]byte(sample)); err != nil || index != 1 {
			t.Fatalf("sample=%s index=%d err=%v", sample, index, err)
		}
	}
}
