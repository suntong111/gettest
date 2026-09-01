package task

import (
	"net/url"
	"strings"
)

// BuildOutputRTSP 按行为规则UUID生成唯一输出流，避免多设备或多算法串流。
func BuildOutputRTSP(vmsOutput, jobID string) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(vmsOutput))
	if err != nil || parsed.Scheme != "rtsp" || parsed.Host == "" {
		return "", ErrMediaUnavailable
	}
	stream := sanitize(jobID)
	if stream == "" {
		return "", ErrInvalidParameter
	}
	parsed.Path = "/live/ai-" + stream
	parsed.RawQuery = ""
	parsed.Fragment = ""
	return parsed.String(), nil
}

func sanitize(value string) string {
	var result strings.Builder
	for _, character := range strings.TrimSpace(value) {
		if character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z' || character >= '0' && character <= '9' || character == '-' || character == '_' {
			result.WriteRune(character)
		} else {
			result.WriteByte('_')
		}
	}
	return result.String()
}
