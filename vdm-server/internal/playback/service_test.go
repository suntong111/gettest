package playback

import "testing"

// TestParseTimeAcceptsFrontendAndRFC3339 验证历史录像常用的两种时间格式。
func TestParseTimeAcceptsFrontendAndRFC3339(t *testing.T) {
	for _, value := range []string{"2026-08-26 12:30:00", "2026-08-26T12:30:00+08:00"} {
		if _, err := parseTime(value); err != nil {
			t.Fatalf("value=%q error=%v", value, err)
		}
	}
}
